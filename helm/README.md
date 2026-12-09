# Builder

## TL;DR

```console
helm repo add builder https://zeiss.github.io/builder/helm/charts/
helm install my-builder builder/builder
```
## Overview

The chart deploys the Builder server. It serves:

- the API, login and discovery (`/.well-known/builder-configuration`) on `server.domain`
- the hosted sites on `<site>.<server.domain>`

You have to provide these yourself:

- **PostgreSQL**: the server runs migrations on startup and stores sessions in the database, so multiple replicas are supported.
- **Azure Blob Storage** (account key auth) for the site content.
- **Dex** (or another OIDC issuer) with the clients `builder-app` (browser login) and `builder-cli` (device flow). The server fetches the issuer discovery document **on startup**, so the issuer must be reachable from the pod.
- **Ingress/Gateway** that routes `server.domain` and `*.server.domain` to the service, with a wildcard DNS record and certificate.

## Secrets

Sensitive values should come from an existing Secret loaded via `envFrom`:

```yaml
server:
  existingSecret: builder-env   # keys: BUILDER_POSTGRES_PASSWORD, BUILDER_AZURE_BLOB_CREDENTIALS_KEY, BUILDER_DEX_CLIENT_SECRET
```

Inline values (`server.database.password`, `server.azureBlob.accountKey`, `server.dex.clientSecret`) are rendered into a chart-managed Secret. Use them only for local testing.

## Example

```yaml
server:
  domain: builder.example.com          # sites: <site>.builder.example.com
  oidc:
    issuer: https://builder.example.com/dex
  database:
    host: my-pg.postgres.database.azure.com
    database: builder
    user: builder
    sslMode: require
  azureBlob:
    accountName: mystorageaccount
    containerName: sites
  existingSecret: builder-env
```

## Values

| Key | Default | Description |
|---|---|---|
| `global.image.repository` | `ghcr.io/zeiss/builder/server` | Server image |
| `global.image.tag` | chart `appVersion` | Image tag |
| `server.replicas` | `1` | Replicas (ignored with autoscaling) |
| `server.containerPort` | `3000` | Listen port (`BUILDER_ADDR`) |
| `server.domain` | `builder.internal` | `BUILDER_DOMAIN` |
| `server.apiUrl` | `https://<domain>/api/v1` | `BUILDER_API_URL` |
| `server.environment` | `production` | `BUILDER_ENVIRONMENT` |
| `server.cookieSecure` | `true` | `BUILDER_COOKIE_SECURE` |
| `server.oidc.issuer` | `https://<domain>/dex` | `BUILDER_OIDC_ISSUER` |
| `server.oidc.audience` | `builder-cli` | `BUILDER_OIDC_AUDIENCE` |
| `server.dex.clientId` | `builder-app` | `BUILDER_DEX_CLIENT_ID` |
| `server.dex.callbackUrl` | `https://<domain>/auth/dex/callback` | `BUILDER_DEX_CALLBACK_URL` |
| `server.dex.loginUrl` | `https://<domain>/login/dex` | `BUILDER_DEX_LOGIN_URL` |
| `server.database.*` | host `localhost`, port `5432`, db/user `builder`, sslMode `require` | `BUILDER_POSTGRES_*` |
| `server.azureBlob.accountName` | `""` | `BUILDER_AZURE_BLOB_ACCOUNT_NAME` |
| `server.azureBlob.containerName` | `sites` | `BUILDER_AZURE_BLOB_CONTAINER_NAME` |
| `server.azureBlob.endpoint` | `https://<account>.blob.core.windows.net` | `BUILDER_AZURE_BLOB_ENDPOINT` |
| `server.existingSecret` | `""` | Secret loaded via `envFrom` |
| `server.env` / `server.envFrom` | `[]` | Additional environment |
| `server.serviceAccount.*` | create, no annotations | e.g. Workload Identity annotations |
| `server.service.type` / `.port` | `ClusterIP` / `80` | Service |
| `server.autoscaling.*` | disabled | HPA |
| `server.podDisruptionBudget.*` | disabled | PDB |
| `server.{startup,liveness,readiness}Probe` | `/startupz`, `/livez`, `/readyz` | Probes |
| `server.resources`, `server.podSecurityContext`, `server.securityContext` | non-root, read-only rootfs | Pod hardening |
