import React from "react";

const LABELS = {
  roles: {
    SUPER_ADMIN: "Super Admin",
    ORG_ADMIN: "Organization Admin",
    CLIENT_MANAGER: "Client Manager",
    ANALYST: "Procurement Analyst",
    VIEWER: "Viewer",
    USER: "Standard User",
  } as Record<string, string>,
  dimensions: {
    all: "All Domains",
    compliance_security: "Security & Compliance",
    financial_health: "Financial Health & Debt",
    market_backing: "Market Position & Backing",
    technical_architecture: "Technical & Operational Resilience",
    legal_commercial: "Legal, Privacy & Commercial",
  } as Record<string, string>,
  layers: {
    BASE: "Org Base",
    ORG_BASE: "Org Base",
    SECTOR: "Sector",
    CLIENT: "Client",
    PROCUREMENT: "Procurement",
    AGENT_DIRECT: "Agent Role Pack",
  } as Record<string, string>,
  priorities: {
    DEALBREAKER: "Dealbreaker",
    MUST_HAVE: "Must-Have",
    SCORED: "Scored Criterion",
    ADVISORY: "Advisory",
    NICE_TO_HAVE: "Nice-to-Have",
    CRITICAL: "Critical",
    HIGH: "High",
    STANDARD: "Standard",
  } as Record<string, string>,
  archetypes: {
    DECISION_GATE: "System-1 Probability Gate",
    RESEARCHER: "Domain Researcher",
    AUDITOR: "Red-Team Auditor",
    COORDINATOR: "Lead Coordinator",
  } as Record<string, string>,
  reasoningEfforts: {
    none: "System-1 / Non-Thinking",
    low: "Low Thinking",
    medium: "Medium Thinking",
    high: "High Thinking",
  } as Record<string, string>,
  costTiers: {
    system1_probability: "System-1 Probability (Sub-cent)",
    fast_economy: "Fast Economy ($)",
    balanced: "Balanced ($$)",
    deep_thinking: "Deep Thinking ($$$)",
  } as Record<string, string>,
  workflowModes: {
    PARALLEL_SYNTHESIS: "Parallel Research → Coordinator",
    RESEARCH_AUDIT_SYNTHESIS: "Research → Red-Team Auditor → Coordinator",
    BOUNDED_DEBATE: "AutoGen Bounded Debate (Research ↔ Auditor)",
  } as Record<string, string>,
  modelSources: {
    PROCUREMENT_OVERRIDE: "Procurement Override",
    TEAM_TEMPLATE_SLOT: "Team Slot Model",
    AGENT_TEMPLATE_DEFAULT: "Agent Role Default",
    ORG_SLOT_DEFAULT: "Org Slot Default",
    ORG_GLOBAL_DEFAULT: "Org Global Default",
    ORG_FIRST_ENABLED: "Org Primary Model",
    BUILTIN_FALLBACK: "Built-in Fallback Engine",
  } as Record<string, string>,
  contractTiers: {
    ADVISORY: "Advisory (AI Screening)",
    GROWTH: "Growth (Screening & Shortlist)",
    ENTERPRISE_EXECUTION: "Enterprise Execution",
  } as Record<string, string>,
  contractStatuses: {
    ACTIVE: "Active",
    DRAFT: "Draft",
    PAUSED: "Paused",
    EXPIRED: "Expired",
    TERMINATED: "Terminated",
  } as Record<string, string>,
  procurementStatuses: {
    DRAFT: "Draft",
    ACTIVE: "Active",
    EVALUATING: "AI Evaluating",
    SHORTLISTING: "Shortlisting",
    PROCURING: "Procuring",
    COMPLETED: "Completed",
    ARCHIVED: "Archived",
  } as Record<string, string>,
  stages: {
    IDENTIFIED: "Identified",
    EVALUATING: "AI Evaluating",
    ELIGIBLE: "Eligible",
    SHORTLISTED: "Shortlisted",
    DUE_DILIGENCE: "Due Diligence",
    NEGOTIATION: "Negotiation",
    PROCURED: "Procured",
    REJECTED: "Rejected",
  } as Record<string, string>,
  evalStatuses: {
    PENDING: "Queued",
    IN_PROGRESS: "In Progress",
    RUNNING: "Running",
    COMPLETED: "Completed",
    FAILED: "Failed",
  } as Record<string, string>,
  verdicts: {
    RECOMMENDED: "Recommended",
    CONDITIONAL: "Conditional",
    REJECTED: "Not Recommended",
    PASS: "Pass",
    CAUTION: "Caution",
    FAIL: "Fail",
    VERIFIED: "Audit Verified",
    CHALLENGED: "Audit Challenged",
  } as Record<string, string>,
  fileCategories: {
    BRIEF: "Procurement Brief",
    EVALUATION_DOSSIER: "AI Evaluation Dossier",
    NOTE_ATTACHMENT: "Note Attachment",
    COMPLIANCE_EVIDENCE: "Compliance Evidence",
    CONTRACT_DOC: "Contract Document",
  } as Record<string, string>,
  invitationStatuses: {
    PENDING: "Pending",
    ACCEPTED: "Accepted",
    EXPIRED: "Expired",
    CANCELLED: "Cancelled",
  } as Record<string, string>,
  providerCategories: {
    builtin: "Built-in Engine",
    decision: "System-1 Probability / Decision",
    api: "Cloud / HTTP API",
    cli: "Subscription CLI",
  } as Record<string, string>,
  policies: {
    ViewerPolicy: "Viewer Policy",
    AnalystPolicy: "Procurement Analyst Policy",
    ClientManagerPolicy: "Client Manager Policy (Scoped)",
    OrgAdminPolicy: "Organization Admin Policy",
    SuperAdminPolicy: "Super Admin Policy",
  } as Record<string, string>,
  resources: {
    "*": "All Organization Resources",
    "scoped:assigned_clients_and_teams": "Assigned Clients & Teams Only",
  } as Record<string, string>,
};

export function humanizeCode(raw?: string): string {
  if (!raw) return "—";
  return raw
    .replace(/[_-]+/g, " ")
    .replace(/([a-z])([A-Z])/g, "$1 $2")
    .toLowerCase()
    .replace(/\b\w/g, (ch) => ch.toUpperCase());
}

export const formatLabel = {
  role: (c?: string) => (c ? LABELS.roles[c] || humanizeCode(c) : "—"),
  dimension: (c?: string) => (c ? LABELS.dimensions[c] || humanizeCode(c) : "—"),
  layer: (c?: string) => (c ? LABELS.layers[c] || humanizeCode(c) : "—"),
  priority: (c?: string) => (c ? LABELS.priorities[c] || humanizeCode(c) : "—"),
  archetype: (c?: string) => (c ? LABELS.archetypes[c] || humanizeCode(c) : "—"),
  reasoningEffort: (c?: string) => (c ? LABELS.reasoningEfforts[c] || humanizeCode(c) : "Default Thinking"),
  costTier: (c?: string) => (c ? LABELS.costTiers[c] || humanizeCode(c) : "Balanced"),
  workflowMode: (c?: string) => (c ? LABELS.workflowModes[c] || humanizeCode(c) : "—"),
  modelSource: (c?: string) => (c ? LABELS.modelSources[c] || humanizeCode(c) : "—"),
  contractTier: (c?: string) => (c ? LABELS.contractTiers[c] || humanizeCode(c) : "—"),
  contractStatus: (c?: string) => (c ? LABELS.contractStatuses[c] || humanizeCode(c) : "—"),
  procurementStatus: (c?: string) => (c ? LABELS.procurementStatuses[c] || humanizeCode(c) : "—"),
  stage: (c?: string) => (c ? LABELS.stages[c] || humanizeCode(c) : "—"),
  evalStatus: (c?: string) => (c ? LABELS.evalStatuses[c] || humanizeCode(c) : "—"),
  verdict: (c?: string) => (c ? LABELS.verdicts[c] || humanizeCode(c) : "—"),
  fileCategory: (c?: string) => (c ? LABELS.fileCategories[c] || humanizeCode(c) : "—"),
  invitationStatus: (c?: string) => (c ? LABELS.invitationStatuses[c] || humanizeCode(c) : "—"),
  providerCategory: (c?: string) => (c ? LABELS.providerCategories[c] || humanizeCode(c) : "—"),
  policyName: (c?: string) => (c ? LABELS.policies[c] || humanizeCode(c) : "—"),
  resourceScope: (c?: string) => (c ? LABELS.resources[c] || humanizeCode(c) : "—"),
};

// Backwards-compatible hook & provider wrapper for clean ergonomics across pages.
export function I18nProvider({ children }: { children: React.ReactNode }) {
  return <>{children}</>;
}

export function useI18n() {
  return formatLabel;
}
