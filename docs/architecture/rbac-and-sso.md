# Multi-Org Isolation, SSO & RBAC Policies

## 1. Organization Tenancy

Every business resource (`clients`, `contract_plans`, `base_rules`, `sectors`, `team_blueprints`, `procurements`, `candidate_companies`, `evaluation_runs`, `procurement_files`, `company_notes`, `scheduled_meetings`, `share_links`, `teams`, `models`, and `user_permissions`) carries an `org_id` column enforced in both the repository queries and `ManagementUseCase`.

Users can belong to multiple organizations with distinct roles per organization and switch active contexts via the sidebar **Organization Switcher**.

## 2. Enterprise OAuth 2.0 / OIDC PKCE SSO

Adapted from `drawdiagrams` and `cns-proxy`:

- Supports **Google Workspace**, **Okta**, **Microsoft Entra ID**, and **GitHub** out of the box via `OAUTH_<PROVIDER>_*` environment variables.
- Uses HMAC-signed CSRF state cookies (`__evals_sso_state`) + **PKCE (`S256`)** code challenges.
- **Organization Onboarding via SSO:**
  1. **Invitation Link Binding:** Visiting `/login?invite=<token>` passes the invite token through the signed OAuth state payload so completing SSO automatically joins the invited organization and team with the invited role.
  2. **Allowed SSO Email Domains:** Organizations can configure `allowedSsoDomains` (e.g., `apex.io`). Any user authenticating via SSO with a verified matching email domain automatically receives membership in that organization.

## 3. Declarative YAML RBAC & Deny-Override (`safetrack` Port)

Policies are declared in `packages/be-shared/config/policies.go.yml` and evaluated in `RBACEvaluator.Evaluate`:

| Role | Policy Summary | Client Scope |
| --- | --- | --- |
| `SUPER_ADMIN` | Global platform wildcard (`*`) | Unrestricted |
| `ORG_ADMIN` | `eval:*` Allow within org; explicit `Deny` on `eval:system:config` and `eval:role:assignSuperAdmin` | All clients in org |
| `CLIENT_MANAGER` | Manage clients, contracts, procurements, companies, evaluations, notes, meetings, files, and share links; explicit `Deny` on org/team/RBAC/sector/model admin and client deletion | **Strictly scoped** (`scoped:assigned_clients_and_teams`) |
| `ANALYST` | Read org data + create/update candidate companies, advance stages, run AI evaluations, create notes/files/meetings | All clients in org |
| `VIEWER` | Read-only access across org resources | All clients in org |

### Evaluation Precedence
1. `SUPER_ADMIN` short-circuit (`Allow`)
2. Collect matching statements from Global Role YAML + Organization Role YAML + Database `user_permissions` overrides
3. **Explicit `Deny` overrides everything** → followed by **Explicit `Allow`** → followed by **Implicit `Deny`**

## 4. `CLIENT_MANAGER` User & Team Assignment Scoping

When a `CLIENT_MANAGER` accesses clients, contracts, or procurements, `RBACEvaluator.Evaluate` returns `AccessDecision{Allowed: true, ScopedToAssignment: true}`.

`CanAccessClient` and `FilterVisibleClients` then verify:
- `actor.ID` is listed in `client.AssignedUserIDs`, **OR**
- Any team in `TeamIDsForUser(orgID, actor.ID)` is listed in `client.AssignedTeamIDs`.

Unassigned clients (and their contracts, procurements, companies, notes, files, and evaluations) are completely invisible and inaccessible (`403 Forbidden`) to that `CLIENT_MANAGER`.
