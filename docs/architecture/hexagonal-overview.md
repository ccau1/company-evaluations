# Hexagonal Architecture Overview

All backend modules (`packages/be-shared`, `packages/be-server`, and `packages/be-worker`) follow **Hexagonal Architecture (Ports & Adapters)**. Domain entities and application services depend exclusively on interfaces (`ports`) and never import HTTP routers, SQL drivers, or third-party SDKs.

## Monorepo Layout

```text
company-evaluations/
├── go.work                      # Links shared, server, and worker Go modules
├── docker-compose.yaml          # Production topology (Postgres, Server, Worker x2, Admin SSR, Portal SSR)
├── docker-compose.dev.yaml      # Hot-reload development overrides
├── docs/                        # Nested context, architecture, and operations documentation
└── packages/
    ├── be-shared/               # Shared Go Hexagonal Core & Outbound Adapters
    │   ├── config/              # Embedded Safetrack-style YAML RBAC policies
    │   ├── core/
    │   │   ├── domain/          # Pure Go entities & value objects
    │   │   ├── ports/           # Repository, Auth/SSO, LLM, and FileStorage ports
    │   │   └── services/        # RBACEvaluator, ModelManager, TeamCompiler
    │   └── adapters/outbound/   # crypto, sso, policyyaml, datastore (PG/SQLite), filestore, llm
    ├── be-server/               # Go Hexagonal Management & Share API Server (:8080)
    │   ├── cmd/server/          # Composition root & dependency injection
    │   └── internal/
    │       ├── core/services/   # AuthUseCase, ManagementUseCase, SharePortalUseCase, SeedDemoData
    │       └── adapters/inbound/httpapi/ # REST router, cookie/Bearer auth, CORS, streaming downloads
    ├── be-worker/               # Go Hexagonal Multi-Pod AI Evaluation Worker (:8081 healthz)
    │   ├── cmd/worker/          # Worker pod composition root
    │   └── internal/
    │       ├── core/ports/      # BatchProcessorPort
    │       ├── core/services/   # EvaluationOrchestrator (claims ~3 jobs, runs specialist + synth pod)
    │       └── adapters/inbound/poller/  # Polling loop, graceful shutdown, /healthz endpoint
    ├── fe-admin/                # React 19 + Vite 6 + Express SSR Internal Management App (:5173)
    └── fe-client-portal/        # React 19 + Vite 6 + Express SSR External Share Portal (:5174)
```

## Service & Port Topology

```mermaid
flowchart TB
    subgraph Users["Actors"]
      Staff["Internal Org Users\n(Admin / Client Mgr / Analyst / Viewer)"]
      ExtClient["External Client\n(Password Share Link)"]
    end

    subgraph Frontends["React 19 + Vite 6 SSR Tier"]
      AdminSSR["packages/fe-admin (:5173)\nExpress + Vite SSR"]
      PortalSSR["packages/fe-client-portal (:5174)\nExpress + Vite SSR (/s/:token)"]
    end

    subgraph ControlPlane["Go Hexagonal Backend"]
      Server["packages/be-server (:8080)\nInbound HTTP -> UseCases -> Outbound Ports"]
      Worker1["packages/be-worker Pod 1 (:8081)\nBatch Poller (~3 jobs) -> EvaluationOrchestrator"]
      Worker2["packages/be-worker Pod N (:8081)\nBatch Poller (~3 jobs) -> EvaluationOrchestrator"]
    end

    subgraph Infra["Persistence & External Providers"]
      DB[("PostgreSQL 16\nor SQLite WAL")]
      FS[("Shared File Volume\nUploads & AI Dossiers")]
      IdP["OAuth / OIDC SSO\n(Google, Okta, Entra, GitHub)"]
      LLMs["LLM & CLI Providers\n(OpenAI, Anthropic, Gemini, Ollama, Claude/Gemini CLI)"]
    end

    Staff --> AdminSSR
    ExtClient --> PortalSSR
    AdminSSR -->|"/api/* (Cookie + Bearer)"| Server
    PortalSSR -->|"/api/public/shares/*"| Server
    Server --> DB & FS & IdP & LLMs
    Worker1 & Worker2 -->|"Atomic Batch Lease\n(SKIP LOCKED)"| DB
    Worker1 & Worker2 --> FS & LLMs
```
