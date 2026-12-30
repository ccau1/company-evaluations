# Getting Started & Deployment

## 1. Docker Compose (Recommended Full Stack)

Runs PostgreSQL 16, `evals-server`, **2 multi-pod `evals-worker` replicas**, `admin` (Vite SSR), and `client-portal` (Vite SSR):

```bash
# Development mode (live source mounts)
make up

# Or build production images
make up-prod
```

 endpoints:
- **Admin App (SSR):** http://localhost:5173
- **Client Share Portal (SSR):** http://localhost:5174/s/demo-northstar-2026 (password: `northstar`)
- **Management Server Health:** http://localhost:8080/healthz

Scale worker pods dynamically:
```bash
make scale-workers N=4
```

## 2. Zero-Setup Local SQLite Development

If `DATABASE_URL` is omitted, both `evals-server` and `evals-worker` automatically use `./data/evals.sqlite` (WAL mode):

```bash
# 1. Start Go Management API (:8080)
go run ./packages/be-server/cmd/server

# 2. Start Go AI Evaluation Worker Pod (:8081 health probe)
go run ./packages/be-worker/cmd/worker

# 3. Start Internal Admin SSR App (:5173)
cd packages/fe-admin && npm install && npm run dev

# 4. Start External Client Share Portal SSR App (:5174)
cd packages/fe-client-portal && npm install && npm run dev
```

## 3. Environment Configuration

See [`.env.example`](../../.env.example) at the repository root:

| Variable | Default | Description |
| --- | --- | --- |
| `DATABASE_URL` | `""` (SQLite) | `postgres://...` for PostgreSQL or `sqlite://./data/evals.sqlite` |
| `DATA_DIR` | `./data` | Base directory for uploaded documents, generated AI dossiers, and SQLite DB |
| `JWT_SECRET` | dev fallback | HMAC-SHA256 signing key for user sessions, SSO CSRF state, and share sessions |
| `WORKER_BATCH_SIZE` | `3` | Number of `PENDING` company evaluations claimed per worker pod poll cycle |
| `WORKER_POLL_SECONDS` | `3` | Polling interval in seconds for worker pods |
| `OAUTH_LOCAL_ENABLED` | `true` | Enable/disable local email+password authentication alongside SSO |
| `OAUTH_<PROVIDER>_ENABLED` | `false` | Enable `GOOGLE`, `OKTA`, `MICROSOFT`, or `GITHUB` SSO |
| `OAUTH_<PROVIDER>_CLIENT_ID` | `""` | OAuth 2.0 Client ID |
| `OAUTH_<PROVIDER>_CLIENT_SECRET` | `""` | OAuth 2.0 Client Secret |
| `OAUTH_OKTA_ISSUER` | `""` | Okta OIDC issuer URL (e.g., `https://your-org.okta.com`) |
