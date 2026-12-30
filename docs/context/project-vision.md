# Project Vision & Domain Context

## 1. Core Business Purpose

We run an institutional advisory and procurement management platform where organizations manage:

1. **Clients & Their Contracts/Plans:** Each client engages us under a specific contract tier or plan (ranging from AI vendor evaluation advisory up to full end-to-end procurement execution assistance).
2. **Procurement Engagements (Projects):** A procurement represents a concrete sourcing project a client wants to engage in, capturing the client's budget, timeline, strategic needs, and custom expectations.
3. **Candidate Companies & Sector Rubrics:** Within each procurement, multiple candidate companies are added for evaluation. Every company belongs to a **Sector** (e.g., FinTech & Core Banking, Healthcare Cloud, Enterprise SaaS), and each sector defines tailored evaluation parameters:
   - Required security and compliance posture (e.g., SOC2 Type II, ISO 27001, PCI-DSS, HIPAA)
   - Financial healthiness, cash runway, and acceptable debt/leverage thresholds
   - Institutional backing, investor quality, market tenure, and ecosystem connections
4. **Client-Injected Expectations:** Alongside organization base rules and sector parameters, each client's specific needs, must-haves, and dealbreakers for that procurement are injected directly into the evaluation rubric.

## 2. Automated AI Evaluation Teams (Multi-Pod Workers)

For every company added to a procurement for evaluation:

- Management creates a queued evaluation record (`PENDING`) in the database.
- Horizontally scalable **Worker Pods** pick up batches of evaluations (`~3` at a time), transition their status to `IN_PROGRESS`, and assemble a **bounded AI Evaluation Team** (`<= 5` agents, preventing accidental 10-agent sprawl).
- Specialist agents audit their respective dimensions concurrently using prompts compiled from **Base Rules + Sector Parameters/Rules + Procurement/Client Expectations**, followed by a **Lead Procurement Synthesizer** that produces a composite score, eligibility recommendation, risk flags, and a downloadable Markdown **Evaluation Dossier**.

## 3. End-to-End Procurement Tracking & Advisory Collaboration

Evaluating vendors is only the first phase—tracking the full procurement lifecycle enables the business to expand into **assisting clients to procure the chosen companies**:

- **Multi-Company Pipeline Progression:** Multiple eligible companies can advance concurrently through structured procurement stages:
  `IDENTIFIED` → `EVALUATING` → `ELIGIBLE` → `SHORTLISTED` → `DUE_DILIGENCE` → `NEGOTIATION` → `PROCURED` (or `REJECTED`).
- **Progress Notes & Documentation Attachments:** Team members jot timestamped progress notes on each candidate company and attach supporting documents (audit letters, pricing sheets, legal redlines) directly to notes and procurements.
- **Scheduled Meetings:** Coordinate and track vendor due-diligence sessions, SLA reviews, and commercial negotiation meetings per company and procurement.

## 4. Password-Protected External Client Share Links

Clients do not need internal admin accounts to review deliverables:

- Advisors expose **password-protected share links** (`/s/:token`) hosted on a dedicated modern SSR **Client Share Portal** (`packages/fe-client-portal`).
- Clients open the link, enter the shared password, and unlock an executive data room displaying the procurement brief, shortlisted vendor scorecards (when enabled), and downloadable/previewable procurement files and AI evaluation dossiers.

## 5. Multi-Organization Tenancy, SSO & Scoped RBAC

- **Strict Organization Separation:** The platform is multi-tenant by organization. Different organizations invite their own users with password or enterprise **SSO** access, and all data views are strictly isolated by organization.
- **Fine-Grained Roles & Client/Team Scoping:** Multiple roles operate within an organization:
  - `ORG_ADMIN`: Full organizational administration, RBAC overrides, models, sectors, and all clients.
  - `CLIENT_MANAGER`: Scoped strictly to specific clients assigned directly to that user or assigned to an **Advisory Team** the user belongs to.
  - `ANALYST`: Executes AI evaluations, updates company procurement stages, writes notes, uploads files, and schedules meetings.
  - `VIEWER`: Read-only executive and audit visibility.
