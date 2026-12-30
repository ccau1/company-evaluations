# REST API Reference

All endpoints are served by `packages/be-server` (default `:8080`) and proxied by the SSR frontends. Authenticated endpoints accept either the `evals_session` `HttpOnly` cookie or `Authorization: Bearer <token>`.

## Authentication & SSO
- `GET /api/auth/config` — Returns `localEnabled` and active SSO providers
- `POST /api/auth/login` — Password login (`identifier`, `password`, optional `inviteToken`)
- `POST /api/auth/register` — Register new user + organization (or accept `inviteToken`)
- `POST /api/auth/logout` — Clears session cookie
- `GET /api/auth/me?orgId=<optional>` — Returns active user, organizations, active org role, and computed RBAC `allowedActions`
- `GET /api/auth/sso/{provider}?invite=<optional>` — Initiates PKCE OAuth/OIDC flow
- `GET /api/auth/sso/{provider}/callback` — Completes SSO exchange and redirects to Admin UI

## Organization, Teams & RBAC
- `POST /api/orgs` — Create isolated organization
- `GET /api/orgs/{orgId}` / `PATCH /api/orgs/{orgId}` — Read or update org name & `allowedSsoDomains`
- `GET /api/orgs/{orgId}/dashboard` — Scoped executive KPIs, stage funnel, recent AI evaluations, upcoming meetings
- `GET /api/orgs/{orgId}/members` / `PATCH /api/orgs/{orgId}/members/{userId}` / `DELETE ...` — Member role management
- `GET /api/orgs/{orgId}/invitations` / `POST /api/orgs/{orgId}/invitations` — Organization & team invitations
- `GET /api/orgs/{orgId}/teams` / `POST ...` / `PUT .../{teamId}` / `DELETE .../{teamId}` — Manage teams for Client Manager scoping
- `GET /api/orgs/{orgId}/rbac` — Returns loaded YAML role policies, permission catalog, and user overrides
- `POST /api/orgs/{orgId}/rbac/overrides` / `DELETE .../{overrideId}` — Grant or revoke per-user `Allow` / `Deny` overrides

## AI Models Manager (`lemon`-compatible)
- `GET /api/orgs/{orgId}/models` — Lists supported providers, redacted model configs, and per-slot defaults
- `POST /api/orgs/{orgId}/models` / `PUT .../{modelId}` / `DELETE .../{modelId}` — CRUD model configs
- `POST /api/orgs/{orgId}/models/{modelId}/test` — Live connectivity & latency check
- `PATCH /api/orgs/{orgId}/models/reorder` — Update fallback priority order
- `PUT /api/orgs/{orgId}/models/slot-defaults` — Pin default model for an AI agent slot

## Sectors, Rules & Bounded Team Blueprint
- `GET /api/orgs/{orgId}/rules-bundle` — Base rules, sectors, team blueprint, and `hardMaxTeamAgents` (`5`)
- `POST /api/orgs/{orgId}/base-rules` / `PUT .../{ruleId}` / `DELETE .../{ruleId}` — Manage org base rules
- `POST /api/orgs/{orgId}/sectors` / `PUT .../{sectorId}` / `DELETE .../{sectorId}` — Manage sector thresholds & rules
- `PUT /api/orgs/{orgId}/team-blueprint` — Save bounded team slot blueprint (`2..5` agents)
- `GET /api/orgs/{orgId}/team-blueprint/preview?sectorId=...` — Preview deterministic rule distribution per agent slot

## Clients, Contracts & Procurements (Scoped by RBAC)
- `GET /api/orgs/{orgId}/clients` / `POST ...` / `PUT .../{clientId}` / `DELETE .../{clientId}` — Client management & user/team scoping
- `GET /api/orgs/{orgId}/contracts` / `POST ...` / `PUT .../{contractId}` — Client contract plans & tiers
- `GET /api/orgs/{orgId}/procurements` / `POST ...` / `GET .../{procurementId}` / `PUT .../{procurementId}` / `DELETE ...` — Procurement engagements
- `POST /api/orgs/{orgId}/procurements/{procurementId}/companies` / `PUT .../{companyId}` — Add/edit candidate companies
- `PATCH /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/stage` — Advance procurement stage & eligibility
- `POST /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/evaluate` — Queue `PENDING` AI evaluation for worker pods
- `POST /api/orgs/{orgId}/procurements/{procurementId}/files` / `GET /api/orgs/{orgId}/files/{fileId}/download` — Upload & download files
- `POST /api/orgs/{orgId}/procurements/{procurementId}/notes` / `DELETE .../{noteId}` — Company progress notes with attachments
- `POST /api/orgs/{orgId}/procurements/{procurementId}/meetings` / `PUT .../{meetingId}` / `DELETE .../{meetingId}` — Scheduled meetings
- `POST /api/orgs/{orgId}/procurements/{procurementId}/shares` / `DELETE .../{shareId}` — Create/revoke password-protected share links

## External Client Share Portal (Public Surface)
- `GET /api/public/shares/{token}` — Safe SSR metadata (plus unlocked room if `evals_share_session` cookie is valid)
- `POST /api/public/shares/{token}/unlock` — Verifies password and issues scoped `evals_share_session` cookie
- `GET /api/public/shares/{token}/files/{fileId}/download` — Downloads or previews exposed procurement files & AI dossiers
