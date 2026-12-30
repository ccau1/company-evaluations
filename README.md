# ProcureAI — Multi-Org Vendor Evaluation & Procurement OS

Multi-tenant procurement management and bounded AI vendor-evaluation platform built with **Go Hexagonal Architecture** on the backend (`packages/be-shared`, `packages/be-server`, `packages/be-worker`) and **React 19 + Vite 6 SSR** on the frontend (`packages/fe-admin`, `packages/fe-client-portal`).

## Monorepo Packages

| Package | Stack | Responsibility |
| --- | --- | --- |
| `packages/be-shared` | Go 1.24 (Hexagonal Core + Outbound Adapters) | Domain entities, hexagonal ports, `safetrack`-ported YAML RBAC evaluator (with user & team client scoping), `lemon`-ported Model Manager & multi-provider LLM client, `drawdiagrams`/`cns-proxy` PBKDF2 + HMAC + PKCE OAuth/OIDC SSO, bounded AI Team Rule Compiler (`<= 5` agents), and unified PostgreSQL / SQLite WAL datastore. |
| `packages/be-server` | Go 1.24 (`net/http`) | Hexagonal Management & Public Share API server. Enforces organization isolation, SSO/local auth, RBAC policies, client/contract management, sectors & rule blueprints, procurement stage tracking, collaboration notes/attachments/meetings, and password-protected client share rooms. |
| `packages/be-worker` | Go 1.24 (Multi-Pod Worker) | Hexagonal background worker pods. Atomically leases batches of `~3` `PENDING` company evaluations (`FOR UPDATE SKIP LOCKED` on Postgres / serialized lease tx on SQLite), compiles the bounded specialist + lead synthesizer AI team, runs specialist audits concurrently, synthesizes final eligibility/verdict, and writes Markdown Evaluation Dossiers. |
| `packages/fe-admin` | React 19 + Vite 6 + Express SSR + Tailwind | Internal multi-organization management web app (`:5173`) with true server-side rendering, cookie forwarding, org switcher, pipeline tracker, live AI evaluation pod inspector, models manager, and RBAC settings. |
| `packages/fe-client-portal` | React 19 + Vite 6 + Express SSR + Tailwind | Dedicated external client data room app (`:5174`) serving password-protected procurement links (`/s/:token`) with SSR metadata, password unlock gate, inline dossier viewer, and file downloads. |

## Quick Start

### Option A: Docker Compose (PostgreSQL + Server + 2 Worker Pods + Admin SSR + Client Portal SSR)

```bash
make up
```

- **Admin App (SSR):** http://localhost:5173
- **Client Share Portal (SSR):** http://localhost:5174/s/demo-northstar-2026 (demo password: `northstar`)
- **Server API:** http://localhost:8080/healthz

### Option B: Zero-Setup Local SQLite Mode

When `DATABASE_URL` is unset, `evals-server` and `evals-worker` automatically share `./data/evals.sqlite` in WAL mode:

```bash
# Terminal 1: Go Management Server (auto-seeds demo org & procurement)
go run ./packages/be-server/cmd/server

# Terminal 2: Go AI Evaluation Worker Pod (claims ~3 pending evaluations per batch)
go run ./packages/be-worker/cmd/worker

# Terminal 3: Admin App (React + Vite SSR on :5173)
cd packages/fe-admin && npm install && npm run dev

# Terminal 4: Client Share Portal (React + Vite SSR on :5174)
cd packages/fe-client-portal && npm install && npm run dev
```

## Demo Personas (Auto-Seeded on Empty DB)

| Persona | Credentials | Role & Visibility |
| --- | --- | --- |
| Elena Vance | `admin@apex.io` / `admin123` | `ORG_ADMIN` — Full organization, RBAC overrides, models, sectors, all clients |
| Marcus Chen | `manager@apex.io` / `manager123` | `CLIENT_MANAGER` — Strictly scoped to clients assigned to Marcus or `FinTech Deal Desk` (`Northstar Digital Bank` visible; `BioGenix Health` hidden) |
| Priya Nair | `analyst@apex.io` / `analyst123` | `ANALYST` — Runs AI evaluations, updates stages, jots notes, schedules meetings |
| Liam O'Connor | `viewer@apex.io` / `viewer123` | `VIEWER` — Read-only audit visibility across the organization |

See [docs/README.md](docs/README.md) for the nested documentation hub (`docs/context/`, `docs/architecture/`, and `docs/operations/`).
