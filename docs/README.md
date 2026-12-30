# Documentation Hub

Structured documentation for **ProcureAI (`company-evaluations`)**, organized into nested topic folders covering business context, system architecture, AI worker design, security/RBAC, and operations.

## Directory Structure

- **[`context/`](./context/)** — Original product vision, domain workflows, and code reuse lineage
  - [Project Vision & Domain Context](./context/project-vision.md) — Complete capture of the business problem, user journeys, procurement lifecycle, and requirements
  - [Ecosystem Lineage & Service Reuse](./context/repo-lineage.md) — How `safetrack`, `lemon`, `drawdiagrams`, `cns-proxy`, and `ai-chat-engine` were adapted into Go Hexagonal services
- **[`architecture/`](./architecture/)** — System & software architecture specifications
  - [Hexagonal Architecture Overview](./architecture/hexagonal-overview.md) — Monorepo packages, Ports & Adapters layers, and service interaction diagrams
  - [AI Evaluation Teams & Multi-Pod Workers](./architecture/ai-evaluation-workers.md) — Batch job leasing (`~3` evaluations/pod), anti-sprawl team blueprint (`<= 5` agents), 3-layer rule routing, and `lemon`-style model resolution
  - [Multi-Org Isolation, SSO & RBAC Policies](./architecture/rbac-and-sso.md) — Organization tenancy, PKCE OAuth/OIDC SSO, `safetrack`-style YAML Deny-override policies, and `CLIENT_MANAGER` user/team scoping
  - [Data Model & Unified Storage](./architecture/data-model-and-storage.md) — Entity-relationship model, PostgreSQL + SQLite WAL dual-engine design, and file storage
  - [React Vite SSR Frontends & Client Share Portal](./architecture/ssr-frontends-and-client-portal.md) — Dual SSR apps (`packages/fe-admin` and `packages/fe-client-portal`) and password-gated procurement data rooms
- **[`operations/`](./operations/)** — Running, scaling, and integrating with the platform
  - [Getting Started & Deployment](./operations/getting-started.md) — Zero-setup SQLite mode, Docker Compose (`make up`), scaling worker pods, and environment variables
  - [REST API Reference](./operations/rest-api.md) — Endpoint catalog across authentication, management, worker outputs, and public share rooms
