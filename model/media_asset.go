package model

import (
	"encoding/json"

	"github.com/QuantumNous/new-api/common"
)

const (
	MediaAssetKindUpload     = "upload"
	MediaAssetKindImageAudit = "image_audit"
)

// MediaAsset records ownership of an upstream asset without storing the media
// itself or the upstream channel credential.
type MediaAsset struct {
	ID          int64           `json:"-" gorm:"primaryKey;autoIncrement"`
	UserID      int             `json:"-" gorm:"index;uniqueIndex:idx_media_asset_owner"`
	TokenID     int             `json:"-" gorm:"index"`
	ResourceID  string          `json:"id" gorm:"type:varchar(191);uniqueIndex:idx_media_asset_owner"`
	AssetID     string          `json:"asset_id" gorm:"type:varchar(191);index"`
	Kind        string          `json:"kind" gorm:"type:varchar(32);index;uniqueIndex:idx_media_asset_owner"`
	Status      string          `json:"status" gorm:"type:varchar(32);index"`
	ContentType string          `json:"content_type,omitempty" gorm:"type:varchar(128)"`
	Size        int64           `json:"size,omitempty"`
	Data        json.RawMessage `json:"data,omitempty" gorm:"type:json"`
	CreatedAt   int64           `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   int64           `json:"updated_at" gorm:"autoUpdateTime"`
}

func SaveMediaAsset(asset *MediaAsset) error {
	return DB.Where("user_id = ? AND kind = ? AND resource_id = ?", asset.UserID, asset.Kind, asset.ResourceID).
		Assign(asset).FirstOrCreate(asset).Error
}

func GetUserMediaAsset(userID int, resourceID, kind string) (*MediaAsset, bool, error) {
	var asset MediaAsset
	query := DB.Where("user_id = ? AND resource_id = ?", userID, resourceID)
	if kind != "" {
		query = query.Where("kind = ?", kind)
	}
	err := query.First(&asset).Error
	exists, err := RecordExist(err)
	return &asset, exists, err
}

func ListUserMediaAssets(userID int, kind string, start, limit int) ([]*MediaAsset, int64, error) {
	query := DB.Model(&MediaAsset{}).Where("user_id = ?", userID)
	if kind != "" {
		query = query.Where("kind = ?", kind)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var assets []*MediaAsset
	if err := query.Order("id DESC").Offset(start).Limit(limit).Find(&assets).Error; err != nil {
		return nil, 0, err
	}
	return assets, total, nil
}

func UserOwnsMediaAssets(userID int, assetIDs []string) (bool, error) {
	if len(assetIDs) == 0 {
		return true, nil
	}
	unique := make(map[string]struct{}, len(assetIDs))
	for _, id := range assetIDs {
		if id != "" {
			unique[id] = struct{}{}
		}
	}
	ids := make([]string, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	var count int64
	err := DB.Model(&MediaAsset{}).Where("user_id = ? AND asset_id IN ?", userID, ids).Distinct("asset_id").Count(&count).Error
	return count == int64(len(ids)), err
}

func (asset *MediaAsset) PublicData() any {
	if len(asset.Data) > 0 {
		var data any
		if err := common.Unmarshal(asset.Data, &data); err == nil {
			return data
		}
	}
	return map[string]any{"id": asset.ResourceID, "status": asset.Status, "created_at": asset.CreatedAt}
}
