package controller

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

var assetURLPattern = regexp.MustCompile(`asset://([A-Za-z0-9_-]+)`)

func CreateUpload(c *gin.Context) {
	proxyMediaCreate(c, model.MediaAssetKindUpload, "/v1/uploads", false)
}

func CreateUploadFromURL(c *gin.Context) {
	proxyMediaCreate(c, model.MediaAssetKindUpload, "/v1/uploads/from-url", true)
}

func CreateImageAudit(c *gin.Context) {
	proxyMediaCreate(c, model.MediaAssetKindImageAudit, "/v1/image-audits", true)
}

func ListUploads(c *gin.Context) {
	listMediaAssets(c, model.MediaAssetKindUpload)
}

func ListImageAudits(c *gin.Context) {
	listMediaAssets(c, model.MediaAssetKindImageAudit)
}

func GetUpload(c *gin.Context) {
	getMediaAsset(c, model.MediaAssetKindUpload)
}

func GetImageAudit(c *gin.Context) {
	getMediaAsset(c, model.MediaAssetKindImageAudit)
}

func listMediaAssets(c *gin.Context, kind string) {
	page := common.GetPageQuery(c)
	assets, total, err := model.ListUserMediaAssets(c.GetInt("id"), kind, page.GetStartIdx(), page.GetPageSize())
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Failed to list media assets")
		return
	}
	items := make([]any, 0, len(assets))
	for _, asset := range assets {
		items = append(items, asset.PublicData())
	}
	c.JSON(http.StatusOK, gin.H{
		"object":   "list",
		"data":     items,
		"has_more": int64(page.GetEndIdx()) < total,
	})
}

func getMediaAsset(c *gin.Context, kind string) {
	asset, exists, err := model.GetUserMediaAsset(c.GetInt("id"), c.Param("id"), kind)
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Failed to retrieve media asset")
		return
	}
	if !exists {
		videoProxyError(c, http.StatusNotFound, "invalid_request_error", "Media asset not found")
		return
	}
	c.JSON(http.StatusOK, asset.PublicData())
}

func proxyMediaCreate(c *gin.Context, kind, upstreamPath string, validateRemoteURL bool) {
	storage, err := common.GetBodyStorage(c)
	if err != nil {
		videoProxyError(c, http.StatusBadRequest, "invalid_request_error", "Unable to read request body")
		return
	}
	maxBytes := int64(envInt("JOJOKEY_MEDIA_MAX_MB", 64)) << 20
	if storage.Size() <= 0 || storage.Size() > maxBytes {
		videoProxyError(c, http.StatusRequestEntityTooLarge, "invalid_request_error", "Media payload exceeds the configured size limit")
		return
	}
	if validateRemoteURL {
		var payload map[string]any
		if err := common.UnmarshalBodyReusable(c, &payload); err != nil {
			videoProxyError(c, http.StatusBadRequest, "invalid_request_error", "Invalid JSON request body")
			return
		}
		remoteURL := firstURL(payload)
		if remoteURL == "" || !validRemoteMediaURL(remoteURL) {
			videoProxyError(c, http.StatusBadRequest, "invalid_request_error", "A public HTTPS media URL is required")
			return
		}
	}

	channel, key, err := jojoKeyVideoChannel()
	if err != nil {
		videoProxyError(c, http.StatusServiceUnavailable, "server_error", err.Error())
		return
	}
	if _, err := storage.Seek(0, io.SeekStart); err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Unable to prepare request body")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), time.Duration(envInt("JOJOKEY_MEDIA_TIMEOUT_SECONDS", 120))*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(channel.GetBaseURL(), "/")+upstreamPath, common.ReaderOnly(storage))
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Unable to create upstream request")
		return
	}
	req.ContentLength = storage.Size()
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", c.GetHeader("Content-Type"))
	req.Header.Set("Accept", "application/json")
	client, err := service.GetHttpClientWithProxy(channel.GetSetting().Proxy)
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Unable to initialize upstream client")
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		videoProxyError(c, http.StatusBadGateway, "upstream_error", "Media upstream request failed")
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		videoProxyError(c, http.StatusBadGateway, "upstream_error", "Unable to read media upstream response")
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		writeMediaResponse(c, resp.StatusCode, body, resp.Header)
		return
	}
	resourceID, assetID := extractMediaIDs(body)
	if resourceID == "" || assetID == "" {
		videoProxyError(c, http.StatusBadGateway, "upstream_error", "Upstream response did not contain a trackable asset id")
		return
	}
	status := gjson.GetBytes(body, "status").String()
	if status == "" {
		status = "ready"
	}
	sanitizedBody := sanitizeMediaResponse(body)
	asset := &model.MediaAsset{
		UserID:      c.GetInt("id"),
		TokenID:     c.GetInt("token_id"),
		ResourceID:  resourceID,
		AssetID:     assetID,
		Kind:        kind,
		Status:      status,
		ContentType: resp.Header.Get("Content-Type"),
		Size:        storage.Size(),
		Data:        append([]byte(nil), sanitizedBody...),
	}
	if err := model.SaveMediaAsset(asset); err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Unable to persist media ownership")
		return
	}
	writeMediaResponse(c, resp.StatusCode, sanitizedBody, resp.Header)
}

func RelayOwnedVideoTask(c *gin.Context) {
	var payload any
	if err := common.UnmarshalBodyReusable(c, &payload); err != nil {
		videoProxyError(c, http.StatusBadRequest, "invalid_request_error", "Invalid video request body")
		return
	}
	assets := make(map[string]struct{})
	collectAssetReferences(payload, assets)
	ids := make([]string, 0, len(assets))
	for id := range assets {
		ids = append(ids, id)
	}
	owned, err := model.UserOwnsMediaAssets(c.GetInt("id"), ids)
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Unable to validate media ownership")
		return
	}
	if !owned {
		videoProxyError(c, http.StatusNotFound, "invalid_request_error", "Referenced media asset not found")
		return
	}
	RelayTask(c)
}

func ListVideos(c *gin.Context) {
	page := common.GetPageQuery(c)
	platforms := []constant.TaskPlatform{
		constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeOpenAI)),
		constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeSora)),
	}
	tasks, total, err := model.ListUserTasksByPlatforms(c.GetInt("id"), page.GetStartIdx(), page.GetPageSize(), platforms)
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Failed to list video tasks")
		return
	}
	items := make([]any, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, task.ToOpenAIVideo())
	}
	c.JSON(http.StatusOK, gin.H{
		"object":   "list",
		"data":     items,
		"has_more": int64(page.GetEndIdx()) < total,
	})
}

func VideoPosterProxy(c *gin.Context) {
	task, exists, err := model.GetByTaskId(c.GetInt("id"), c.Param("task_id"))
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Failed to query task")
		return
	}
	if !exists || task == nil {
		videoProxyError(c, http.StatusNotFound, "invalid_request_error", "Task not found")
		return
	}
	channel, err := model.CacheGetChannel(task.ChannelId)
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Failed to retrieve channel information")
		return
	}
	if channel.Type != constant.ChannelTypeOpenAI && channel.Type != constant.ChannelTypeSora {
		videoProxyError(c, http.StatusNotImplemented, "invalid_request_error", "Poster is not supported for this video channel")
		return
	}
	key, keyErr := taskUpstreamKey(channel, task)
	if keyErr != nil {
		videoProxyError(c, http.StatusServiceUnavailable, "upstream_error", "Video channel has no available key")
		return
	}
	endpoint := fmt.Sprintf("%s/v1/videos/%s/poster", strings.TrimRight(channel.GetBaseURL(), "/"), url.PathEscape(task.GetUpstreamTaskID()))
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+key)
	client, err := service.GetHttpClientWithProxy(channel.GetSetting().Proxy)
	if err != nil {
		videoProxyError(c, http.StatusInternalServerError, "server_error", "Unable to initialize upstream client")
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		videoProxyError(c, http.StatusBadGateway, "upstream_error", "Poster upstream request failed")
		return
	}
	defer resp.Body.Close()
	for _, name := range []string{"Content-Type", "Content-Length", "ETag", "Last-Modified"} {
		if value := resp.Header.Get(name); value != "" {
			c.Header(name, value)
		}
	}
	c.Header("Cache-Control", "private, max-age=300")
	c.Status(resp.StatusCode)
	_, _ = io.Copy(c.Writer, resp.Body)
}

func jojoKeyVideoChannel() (*model.Channel, string, error) {
	channelID := envInt("JOJOKEY_VIDEO_CHANNEL_ID", 0)
	if channelID <= 0 {
		return nil, "", fmt.Errorf("video media channel is not configured")
	}
	channel, err := model.CacheGetChannel(channelID)
	if err != nil || channel == nil || channel.Status != common.ChannelStatusEnabled {
		return nil, "", fmt.Errorf("video media channel is unavailable")
	}
	if channel.GetBaseURL() == "" {
		return nil, "", fmt.Errorf("video media channel has no base URL")
	}
	key, _, keyErr := channel.GetNextEnabledKey()
	if keyErr != nil || strings.TrimSpace(key) == "" {
		return nil, "", fmt.Errorf("video media channel has no available key")
	}
	return channel, key, nil
}

func extractMediaIDs(body []byte) (string, string) {
	resourceID := firstJSONValue(body, "id", "data.id", "upload_id", "data.upload_id", "audit_id", "data.audit_id")
	assetID := firstJSONValue(body, "asset_id", "data.asset_id")
	matches := assetURLPattern.FindSubmatch(body)
	if len(matches) == 2 {
		assetID = string(matches[1])
	}
	resourceID = strings.TrimPrefix(resourceID, "asset://")
	assetID = strings.TrimPrefix(assetID, "asset://")
	if resourceID == "" {
		resourceID = assetID
	}
	if assetID == "" && strings.HasPrefix(resourceID, "asset_") {
		assetID = resourceID
	}
	return resourceID, assetID
}

func firstJSONValue(body []byte, paths ...string) string {
	for _, path := range paths {
		if value := strings.TrimSpace(gjson.GetBytes(body, path).String()); value != "" {
			return value
		}
	}
	return ""
}

func collectAssetReferences(value any, found map[string]struct{}) {
	switch item := value.(type) {
	case string:
		if matches := assetURLPattern.FindStringSubmatch(item); len(matches) == 2 {
			found[matches[1]] = struct{}{}
		}
	case []any:
		for _, child := range item {
			collectAssetReferences(child, found)
		}
	case map[string]any:
		for _, child := range item {
			collectAssetReferences(child, found)
		}
	}
}

func sanitizeMediaResponse(body []byte) []byte {
	var value any
	if err := common.Unmarshal(body, &value); err != nil {
		return body
	}
	scrubMediaValue(value)
	sanitized, err := common.Marshal(value)
	if err != nil {
		return body
	}
	return sanitized
}

func scrubMediaValue(value any) {
	sensitive := map[string]struct{}{
		"held_usd": {}, "cost_usd": {}, "api_key": {}, "token": {}, "key": {},
		"upstream_task_id": {}, "channel_id": {}, "request_headers": {},
	}
	switch item := value.(type) {
	case []any:
		for _, child := range item {
			scrubMediaValue(child)
		}
	case map[string]any:
		for key, child := range item {
			if _, blocked := sensitive[strings.ToLower(key)]; blocked {
				delete(item, key)
				continue
			}
			scrubMediaValue(child)
		}
	}
}

func firstURL(payload map[string]any) string {
	for _, key := range []string{"url", "source_url", "image_url"} {
		if value, ok := payload[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func validRemoteMediaURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
		return false
	}
	setting := system_setting.GetFetchSetting()
	return common.ValidateURLWithFetchSetting(raw, true, false, setting.DomainFilterMode, setting.IpFilterMode, setting.DomainList, setting.IpList, []string{"443"}, true) == nil
}

func writeMediaResponse(c *gin.Context, status int, body []byte, header http.Header) {
	c.Header("Content-Type", header.Get("Content-Type"))
	for _, name := range []string{"X-Request-Id", "Request-Id"} {
		if value := header.Get(name); value != "" {
			c.Header(name, value)
		}
	}
	c.Status(status)
	_, _ = c.Writer.Write(body)
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name)))
	if err != nil {
		return fallback
	}
	return value
}
