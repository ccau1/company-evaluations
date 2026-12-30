# Composable AutoGen AI Teams, 4-Layer Rules & Multi-Pod EKS Workers

## Terminology: EKS Worker Pods vs. AI Evaluation Teams

- **Worker Pod (`packages/be-worker`):** An **AWS EKS / Kubernetes application pod** (container replica in a Kubernetes `Deployment`). Each EKS worker pod identifies itself via `POD_NAME` (Kubernetes Downward API `metadata.name`) or `os.Hostname()`, exposes `:8081/healthz`, and atomically claims batches of `~3` queued company evaluations from PostgreSQL (`FOR UPDATE SKIP LOCKED`).
- **AI Evaluation Team (`domain.TeamTemplate`):** A reusable, bounded multi-agent squad (default cap `<= 5` agents and `<= 5` debate rounds, admin-configurable per organization in **Organization Settings**) composed of reusable **Agent Role Templates** (`RESEARCHER`, `AUDITOR`, `COORDINATOR`) executed *in-process* by a worker pod.

## 1. Separation of Concerns: Layered Rules (Researchers) vs. Layered Audit Concerns (Auditor)

Inspired by AWS IAM composable policies and AutoGen multi-agent roles, the platform separates **domain compliance criteria** from **red-team skepticism**:

1. **4-Layer Stacked Evaluation Rules (`ORG_BASE → SECTOR → CLIENT → PROCUREMENT`):**
   - **Layer 1 (`ORG_BASE`) & Layer 2 (`SECTOR`):** Support both inline rules and reusable **Rule Groups (Packs)** with optional **Group-level Conditions** and optional **Individual Rule Conditions** (`contractTier`, `company.country`, `company.estimatedRunwayMonths`, `company.estimatedDebtToEquity`, `company.yearsInMarket`, `company.certifications`, `sectorId`, `clientId`).
   - **Layer 3 (`CLIENT`) & Layer 4 (`PROCUREMENT`):** Scoped directly to a single client or procurement (no condition expressions needed) and inherited automatically.
   - **Auto-Picked by `RESEARCHER` Agents:** Each Researcher subscribes to domain tags (`compliance_security`, `financial_health`, `market_backing`, `technical_architecture`, `legal_commercial`, or custom domains). Active rules are routed automatically, with a **zero-orphan fallback Researcher** ensuring no active rule is ever dropped.
2. **4-Layer Stacked Audit Concerns (`ORG_BASE → SECTOR → CLIENT → PROCUREMENT`):**
   - Routed directly to **`AUDITOR` (Red-Team Auditor)** agents alongside all Researcher draft reports and active `[DEALBREAKER]` titles so the Auditor challenges weak evidence, probes blind spots, and checks cross-domain consistency rather than repeating Researcher checklists.
3. **`COORDINATOR` (Lead Procurement Coordinator):**
   - Weighs Researcher reports and Red-Team Auditor critiques against client expectations to produce the final composite score, verdict (`RECOMMENDED | CONDITIONAL | REJECTED`), next-step eligibility, and Executive Markdown Dossier.

## 2. AutoGen Workflow Modes & Sector Team Attachment

Admins compose reusable **Agent Templates** into **AI Team Templates** using three structured workflow modes:

- `PARALLEL_SYNTHESIS`: `Researchers (parallel) → Coordinator` (fast screening).
- `RESEARCH_AUDIT_SYNTHESIS`: `Researchers (parallel) → Red-Team Auditor → Coordinator` (standard institutional default).
- `BOUNDED_DEBATE`: `Researchers (parallel) → [Red-Team Auditor Critique ↔ Researcher Rebuttal loop up to DebateRounds <= Org MaxDebateRounds (default 5), with early-exit on convergence] → Coordinator`.

### Sector AI Team Attachment (1 Default + Optional Conditional/Alternate Teams)
- Each **Sector** defines a **Default AI Evaluation Team** (falling back to the Organization Default Team) plus optional **Conditional / Alternate Team Bindings** (for example, automatically upgrading `FinTech & Core Banking` evaluations to the `Regulated Deep-Debate AutoGen Team` when `contractTier IN [ENTERPRISE_EXECUTION]`).
- Analysts can also preview the full compiled plan in **AI Teams & Agents → Team & Rule Simulator** or select a specific AI Team Template on-demand when triggering an evaluation run.

## 3. Cascading 6-Step Per-Agent Model Resolution

Each agent slot resolves its `ModelConfig` independently and records `modelResolutionSource` in the compiled snapshot:

1. `procurement.slotModelOverrides[slotKey]` (`PROCUREMENT_OVERRIDE`)
2. `teamTemplateSlot.modelOverrideId` (`TEAM_TEMPLATE_SLOT`)
3. `agentTemplate.defaultModelId` (`AGENT_TEMPLATE_DEFAULT`)
4. `slot_model_defaults[orgId, slotKey]` (`ORG_SLOT_DEFAULT`)
5. `slot_model_defaults[orgId, "default"]` or first enabled org model (`ORG_GLOBAL_DEFAULT` / `ORG_FIRST_ENABLED`)
6. `builtin-structured-evaluator` (`BUILTIN_FALLBACK`)

## 4. Jev System-1 Probability Gatekeepers (`DECISION_GATE`) & Thinking / Cost Optimization

To optimize compute spend and reasoning latency across multi-agent evaluations, the platform pairs **System-1 Calibrated Probability Decision Models** with **System-2 Generative / Thinking LLMs**:

1. **TypeSafe AI Jev (`/v1/systemone`) & Built-in Jev Engine:**
   - Supports `typesafe-jev` (`https://api.typesafe.ai/v1/systemone`), `jev-compatible` local/gateway endpoints, and the zero-key `builtin-jev` (`__builtin_jev_system1__`) calibrated probability engine.
   - Instead of generating free-text tokens, Jev models evaluate structured decision questions in a single sub-second request:
     - `noul`: `[0.0 .. 1.0]` calibrated boolean compliance probability for active `[DEALBREAKER]` and `[MUST_HAVE]` rules.
     - `choice`: Categorical probability distribution (`PASS`, `CAUTION`, `FAIL`) + calibration confidence.
     - `score`: Ordinal 1–5 rubric expectation mapped to a 0–100 score.
2. **Stage-0 `DECISION_GATE` Archetype & Optional Dealbreaker Short-Circuit:**
   - Slots using the `DECISION_GATE` archetype run in **Stage 0** before System-2 `RESEARCHER`, `AUDITOR`, and `COORDINATOR` agents.
   - When **`enableGateShortCircuit`** is enabled on a Team Template (such as the seeded *Cost-Optimized Jev Probability Gate + Hybrid Team*) and a Stage-0 gate outputs a high-confidence `FAIL` verdict on a mandatory dealbreaker, the orchestrator automatically short-circuits downstream System-2 LLM calls and generates a complete Gate Dossier immediately.
   - If the candidate passes Stage 0 (or short-circuiting is disabled), the calibrated probability table is injected into Stage-1 Researchers and the Final Coordinator as quantitative prior evidence.
3. **Per-Agent Thinking Effort & Cost Tiers:**
   - Models and agent slots independently configure **Thinking / Reasoning Effort** (`none`, `low`, `medium`, `high` — forwarded as `reasoning_effort` for OpenAI/o-series/compatible gateways and `thinking.budget_tokens` for Anthropic Claude 3.7+) and **Cost Tiers** (`system1_probability`, `fast_economy`, `balanced`, `deep_thinking`).
   - Recommended hybrid assignment:
     - `DECISION_GATE`: TypeSafe Jev (`none` thinking, `system1_probability` sub-cent tier)
     - `RESEARCHER`: Fast economy model (`low` thinking, `fast_economy` tier)
     - `AUDITOR`: High-scrutiny reasoning model (`high` thinking, `deep_thinking` tier)
     - `COORDINATOR`: Balanced synthesis model (`medium` thinking, `balanced` tier)

## 5. Standardized Dynamic Final Output & Stored PDF Evaluation Reports

Every completed AI Evaluation Team run produces two standardized deliverables:

1. **Dynamic Standardized Vendor Card Output (`standardizedOutput` / `latestOutput`):**
   ```json
   {
     "total_score": 87,
     "stats": [
       { "label": "Debt/Equity", "stat": "0.42x" },
       { "label": "Runway", "stat": "36mo" },
       { "label": "Throughput", "stat": "15k+ TPS" }
     ],
     "labels": ["SOC2 Type II", "ISO 27001", "PCI-DSS", "DORA Ready"],
     "synopsis": "Cash-flow positive European payment ledger meeting all EU sovereign KMS and SEPA Instant requirements."
   }
   ```
   - Persisted on `evaluation_runs.standardized_output_json` and synced to `candidate_companies.latest_output_json`, powering dynamic vendor cards in both the Admin Procurement Pipeline (`fe-admin`) and password-protected Client Data Rooms (`fe-client-portal`).
2. **Stored Multi-Page Institutional PDF Report (`application/pdf`):**
   - Rendered via the zero-dependency pure-Go PDF 1.4 builder (`packages/be-shared/core/services/pdf_report.go`) and stored in `FileStoragePort` + `procurement_files` (`Category: "EVALUATION_DOSSIER"`, `MimeType: "application/pdf"`).
   - Ready for instant in-app modal preview (`?inline=1` `Content-Disposition: inline`) and direct `.pdf` download across company cards, evaluation runs, procurement files, and external client share links.
