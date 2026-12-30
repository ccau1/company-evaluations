# React Vite SSR Frontends & Client Share Portal

The platform provides **two separate React 19 + Vite 6 + TypeScript + Tailwind CSS SSR applications**, each powered by an Express SSR host (`server.mjs`) modeled after `cns-proxy/packages/management/server.js`.

## 1. Internal Management App (`packages/fe-admin` on `:5173`)

- **SSR Pipeline (`src/entry-server.tsx`):**
  1. Receives incoming browser request URL and `Cookie` header from `server.mjs`.
  2. Queries `evals-server` in parallel for `/api/auth/config` and `/api/auth/me` (plus `/api/orgs/{activeOrgId}/dashboard` on `/`).
  3. Renders the full authenticated workspace or login screen via `renderToString(<App initialState={...} />)` and serializes `window.__INITIAL_STATE__` (XSS-escaped).
  4. Hydrates seamlessly on the client via `hydrateRoot` (`src/entry-client.tsx`).
- **API Proxy:** `server.mjs` forwards `/api/*` and `/healthz` directly to `evals-server`, preserving `Cookie`, `Set-Cookie`, OAuth `302` redirects, multipart file uploads, and streaming binary downloads.

## 2. External Client Share Portal (`packages/fe-client-portal` on `:5174`)

Designed specifically for external clients opening password-protected procurement links (`/s/:token`):

- **Strict Surface Isolation:** `packages/fe-client-portal/server.mjs` proxies **only** `/api/public/*` and `/healthz`—internal management `/api/orgs/*` routes are never exposed on the external portal origin.
- **Two-Phase Zero-Leak SSR Security Model:**
  1. **Before Password Entry:** SSR calls `GET /api/public/shares/{token}` without a share cookie. The backend returns *only* `PublicShareMetadata` (organization name, share room label, procurement title/code, and revoked/expired flags). Confidential expectations, vendor scores, and file lists are **never** included in SSR HTML or `window.__INITIAL_STATE__` prior to unlock.
  2. **Password Verification (`POST /api/public/shares/{token}/unlock`):** Verifies the PBKDF2 password hash, increments access telemetry (`access_count`, `last_accessed_at`), and sets an `HttpOnly`, `SameSite=Lax` signed cookie (`evals_share_session`, valid for 6 hours, cryptographically scoped to that exact `ShareLinkID` and `ProcurementID`).
  3. **Unlocked Executive Data Room:** Displays client expectations, evaluated/shortlisted company scorecards (when `includeCompanyScores` is enabled), inline Markdown dossier preview, and file downloads (when `allowDownload` is enabled).
