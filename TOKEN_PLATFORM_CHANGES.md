# Token Platform New API Modifications

This repository contains the New API gateway version deployed by Token
Platform. It is provided under the GNU Affero General Public License v3.0.

## Upstream

- Upstream project: `https://github.com/QuantumNous/new-api`
- Upstream baseline commit: `f8cfbfa4`
- Platform modification commit: `4db87357a52ee1e6f6c474bb77ff7fc246e55d8f`

The public branch must remain pinned to the same source revision as the
deployed gateway image. Deployment-specific secrets, database contents,
customer data, and upstream API credentials are not part of the source code.

## Platform Changes

- Adds customer-scoped media asset upload and lookup APIs.
- Enforces ownership checks for asset references used by video tasks.
- Adds platform model visibility policy enforcement.
- Extends asynchronous video task status and billing reconciliation handling.
- Redacts upstream task identifiers and private billing fields.
- Preserves compatibility with legacy One API users, tokens, and data.
- Provides a reproducible multi-stage container build in
  `Dockerfile.token-platform`.

The complete file-level change set can be inspected with:

```bash
git diff f8cfbfa4..HEAD
```

## Build

Build the gateway image from the repository root:

```bash
docker build -f Dockerfile.token-platform -t token-platform-new-api .
```

The runtime requires its normal New API database and Redis configuration.
Secrets must be supplied at deployment time and must not be committed to this
repository.

## Source Offer

Users interacting with a modified AGPL-covered service over a network must be
offered the Corresponding Source for the version they are using. Operators of
this branch must:

1. Keep this repository or an equivalent source archive publicly accessible.
2. Link to that source from the running service in a prominent location.
3. Keep the source revision synchronized with the deployed image.
4. Preserve `LICENSE`, `NOTICE`, and `THIRD-PARTY-LICENSES.md`.
5. Include the scripts and files required to build the deployed gateway.

See [LICENSE](./LICENSE) for the complete license terms.
