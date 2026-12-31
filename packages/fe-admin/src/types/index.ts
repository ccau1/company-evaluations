export type OrgRole = "ORG_ADMIN" | "CLIENT_MANAGER" | "ANALYST" | "VIEWER";
export type RuleDimension =
  | "all"
  | "compliance_security"
  | "financial_health"
  | "market_backing"
  | "technical_architecture"
  | "legal_commercial"
  | string;

export const CORE_RULE_DOMAINS: { key: string; label: string }[] = [
  { key: "compliance_security", label: "Security & Compliance" },
  { key: "financial_health", label: "Financial Health & Debt" },
  { key: "market_backing", label: "Market Position & Backing" },
  { key: "technical_architecture", label: "Technical & Operational Resilience" },
  { key: "legal_commercial", label: "Legal, Privacy & Commercial" },
];

export interface ConditionClause {
  field: string;
  operator: string;
  values: string[];
}

export interface AuditConcern {
  id?: string;
  orgId?: string;
  layer?: string;
  title: string;
  concern: string;
  severity: "CRITICAL" | "HIGH" | "STANDARD" | string;
  enabled: boolean;
}

export interface RuleStatement {
  id?: string;
  title: string;
  instruction: string;
  dimension: RuleDimension;
  severity: "DEALBREAKER" | "MUST_HAVE" | "SCORED" | "ADVISORY" | string;
  weight: number;
  overrideKey?: string;
  conditions?: ConditionClause[];
  enabled: boolean;
}

export interface RuleGroup {
  id: string;
  orgId: string;
  name: string;
  description: string;
  layerScope: "ORG_BASE" | "REUSABLE" | string;
  defaultTopic: RuleDimension;
  conditions?: ConditionClause[];
  rules: RuleStatement[];
  enabled: boolean;
}

export type AgentArchetype = "DECISION_GATE" | "RESEARCHER" | "AUDITOR" | "COORDINATOR";
export type TeamWorkflowMode = "PARALLEL_SYNTHESIS" | "RESEARCH_AUDIT_SYNTHESIS" | "BOUNDED_DEBATE";

export interface AgentTemplate {
  id: string;
  orgId: string;
  slug: string;
  name: string;
  archetype: AgentArchetype;
  roleFocus: string;
  systemPromptAddon?: string;
  subscribedDomains: RuleDimension[];
  attachedRuleGroupIds: string[];
  defaultModelId?: string;
  defaultReasoningEffort?: string;
}

export interface TeamTemplateSlot {
  slotKey: string;
  agentTemplateId: string;
  titleOverride?: string;
  modelOverrideId?: string;
  reasoningEffortOverride?: string;
  domainsOverride?: RuleDimension[];
  extraRuleGroupIds?: string[];
  isFallbackResearcher?: boolean;
  enabled: boolean;
  order: number;
}

export interface TeamTemplate {
  id: string;
  orgId: string;
  name: string;
  description: string;
  workflowMode: TeamWorkflowMode;
  debateRounds: number;
  enableGateShortCircuit?: boolean;
  isDefault: boolean;
  slots: TeamTemplateSlot[];
}

export interface OrgAISettings {
  maxAgentsPerTeam: number;
  maxDebateRounds: number;
  defaultTeamTemplateId?: string;
}
export type ProcurementStage =
  | "IDENTIFIED"
  | "EVALUATING"
  | "ELIGIBLE"
  | "SHORTLISTED"
  | "DUE_DILIGENCE"
  | "NEGOTIATION"
  | "PROCURED"
  | "REJECTED";

export const PROCUREMENT_STAGES: { key: ProcurementStage; label: string; badgeClass: string }[] = [
  { key: "IDENTIFIED", label: "Identified", badgeClass: "bg-slate-800 text-slate-300 border-slate-700" },
  { key: "EVALUATING", label: "AI Evaluating", badgeClass: "bg-indigo-950 text-indigo-300 border-indigo-700/60" },
  { key: "ELIGIBLE", label: "Eligible", badgeClass: "bg-cyan-950 text-cyan-300 border-cyan-700/60" },
  { key: "SHORTLISTED", label: "Shortlisted", badgeClass: "bg-violet-950 text-violet-300 border-violet-700/60" },
  { key: "DUE_DILIGENCE", label: "Due Diligence", badgeClass: "bg-amber-950 text-amber-300 border-amber-700/60" },
  { key: "NEGOTIATION", label: "Negotiation", badgeClass: "bg-blue-950 text-blue-300 border-blue-700/60" },
  { key: "PROCURED", label: "Procured", badgeClass: "bg-emerald-950 text-emerald-300 border-emerald-700/60" },
  { key: "REJECTED", label: "Rejected", badgeClass: "bg-rose-950 text-rose-300 border-rose-700/60" },
];

export interface User {
  id: string;
  email: string;
  username: string;
  name: string;
  hasPassword: boolean;
  provider?: string;
  globalRole: string;
}

export interface Organization {
  id: string;
  name: string;
  slug: string;
  ownerId: string;
  allowedSsoDomains: string[];
  aiSettings?: OrgAISettings;
  createdAt: string;
}

export interface SSOProviderSummary {
  id: string;
  displayName: string;
  type: string;
  enabled: boolean;
  configured: boolean;
  callbackUrl: string;
}

export interface AuthConfig {
  localEnabled: boolean;
  providers: SSOProviderSummary[];
}

export interface SessionEnvelope {
  token: string;
  user: User;
  organizations: Organization[];
  activeOrgId: string;
  activeOrgRole: OrgRole;
  allowedActions: string[];
  scopedToClient: boolean;
}

export interface DashboardOverview {
  totalClients: number;
  activeContracts: number;
  activeProcurements: number;
  pendingEvaluations: number;
  completedEvaluations: number;
  stageBreakdown: Record<string, number>;
  recentEvaluations: EvaluationRun[];
  upcomingMeetings: ScheduledMeeting[];
}

export interface OrgMember {
  orgId: string;
  userId: string;
  role: OrgRole;
  joinedAt: string;
  userEmail: string;
  userName: string;
  provider?: string;
}

export interface Team {
  id: string;
  orgId: string;
  name: string;
  description: string;
  memberIds: string[];
}

export interface OrgInvitation {
  id: string;
  orgId: string;
  orgName?: string;
  teamId?: string;
  email: string;
  role: OrgRole;
  token: string;
  status: string;
  expiresAt: string;
}

export interface ClientRule {
  id?: string;
  dimension: RuleDimension;
  severity: "DEALBREAKER" | "MUST_HAVE" | "SCORED" | "ADVISORY" | string;
  title: string;
  instruction: string;
  overrideKey?: string;
}

export interface Client {
  id: string;
  orgId: string;
  name: string;
  industry: string;
  website: string;
  primaryContactName: string;
  primaryContactEmail: string;
  notes: string;
  assignedUserIds: string[];
  assignedTeamIds: string[];
  attachedRuleGroupIds?: string[];
  rules?: ClientRule[];
  auditConcerns?: AuditConcern[];
}

export type ContractStatus = "DRAFT" | "ACTIVE" | "PAUSED" | "EXPIRED" | "TERMINATED";

export interface ContractPlan {
  id: string;
  orgId: string;
  clientId: string;
  clientName?: string;
  planName: string;
  tier: "ADVISORY" | "GROWTH" | "ENTERPRISE_EXECUTION";
  status: ContractStatus;
  annualValueUsd: number;
  maxProcurements: number;
  maxEvaluationsPerProcurement: number;
  includesProcurementAssistance: boolean;
  startDate: string;
  endDate: string;
  scopeNotes: string;
  createdAt?: string;
}

export interface BaseRule {
  id: string;
  orgId: string;
  title: string;
  instruction: string;
  dimension: RuleDimension;
  severity?: string;
  overrideKey?: string;
  conditions?: ConditionClause[];
  priority: number;
  enabled: boolean;
}

export interface SectorParameters {
  requiredComplianceLevel: string;
  allowedCertifications: string[];
  maxDebtToEquity: number;
  minRunwayMonths: number;
  minMarketPresenceYears: number;
  requiredBackingTier: string;
}

export interface SectorRule {
  id?: string;
  dimension: RuleDimension;
  severity?: string;
  title: string;
  instruction: string;
  weight: number;
  isDealbreaker: boolean;
  overrideKey?: string;
  conditions?: ConditionClause[];
}

export interface SectorTeamBinding {
  id?: string;
  label: string;
  teamTemplateId: string;
  priority: number;
  conditions: ConditionClause[];
}

export interface Sector {
  id: string;
  orgId: string;
  name: string;
  slug: string;
  description: string;
  parameters: SectorParameters;
  attachedRuleGroupIds?: string[];
  rules: SectorRule[];
  auditConcerns?: AuditConcern[];
  defaultTeamTemplateId?: string;
  teamBindings?: SectorTeamBinding[];
}

export interface AgentSlotSpec {
  slotKey: string;
  title: string;
  roleFocus: string;
  dimension: RuleDimension;
  isSynthesizer: boolean;
  enabled: boolean;
  order: number;
}

export interface TeamBlueprint {
  id: string;
  orgId: string;
  name: string;
  maxAgents: number;
  slots: AgentSlotSpec[];
}

export interface ProcurementRule {
  id?: string;
  dimension: RuleDimension;
  title: string;
  instruction: string;
  priority: "DEALBREAKER" | "MUST_HAVE" | "NICE_TO_HAVE";
}

export interface Procurement {
  id: string;
  orgId: string;
  clientId: string;
  clientName?: string;
  contractId?: string;
  title: string;
  code: string;
  status: string;
  defaultSectorId?: string;
  defaultSectorName?: string;
  teamTemplateId?: string;
  budgetRangeUsd: string;
  targetCompletionDate: string;
  clientExpectations: string;
  attachedRuleGroupIds?: string[];
  rules: ProcurementRule[];
  auditConcerns?: AuditConcern[];
  slotModelOverrides?: Record<string, string>;
  updatedAt: string;
}

export interface StandardizedStatItem {
  label: string;
  stat: string;
}

export interface ScannedSource {
  title: string;
  url: string;
  domain: string;
  faviconUrl?: string;
  summary?: string;
}

export interface StandardizedEvaluationOutput {
  total_score: number;
  stats: StandardizedStatItem[];
  labels: string[];
  synopsis: string;
  sources?: ScannedSource[];
}

export interface CandidateCompany {
  id: string;
  orgId: string;
  procurementId: string;
  sectorId: string;
  sectorName?: string;
  name: string;
  website: string;
  country: string;
  headcountRange: string;
  estimatedDebtToEquity?: number;
  estimatedRunwayMonths?: number;
  yearsInMarket?: number;
  complianceCertifications: string[];
  backingSummary: string;
  marketConnectionNotes: string;
  additionalContext: string;
  stage: ProcurementStage;
  eligibleForNextStep: boolean;
  latestEvaluationId?: string;
  latestEvaluationStatus?: string;
  latestScore?: number;
  latestVerdict?: string;
  latestOutput?: StandardizedEvaluationOutput;
}

export interface AppliedRuleTrace {
  layer: string;
  groupName?: string;
  dimension: RuleDimension;
  severity?: string;
  title: string;
  instruction: string;
  isDealbreaker?: boolean;
  overrodeLayer?: string;
}

export interface AppliedConcernTrace {
  layer: string;
  severity: string;
  title: string;
  concern: string;
}

export interface CompiledAgentTask {
  slotKey: string;
  agentTemplateId?: string;
  agentTitle: string;
  archetype?: AgentArchetype;
  roleFocus: string;
  dimension: RuleDimension;
  subscribedDomains?: RuleDimension[];
  isSynthesizer: boolean;
  isAuditor?: boolean;
  isDecisionGate?: boolean;
  resolvedModelId: string;
  resolvedModelName: string;
  modelResolutionSource?: string;
  resolvedReasoningEffort?: string;
  resolvedCostTier?: string;
  provider: string;
  appliedRules: AppliedRuleTrace[];
  appliedConcerns?: AppliedConcernTrace[];
}

export interface CompiledTeamPlan {
  teamTemplateId?: string;
  blueprintName: string;
  teamSelectionReason?: string;
  workflowMode?: TeamWorkflowMode;
  maxDebateRounds?: number;
  enableGateShortCircuit?: boolean;
  totalAgents: number;
  maxAgentsCap: number;
  companyName: string;
  sectorName: string;
  gates?: CompiledAgentTask[];
  specialists: CompiledAgentTask[];
  auditors?: CompiledAgentTask[];
  synthesizer: CompiledAgentTask;
}

export interface EvaluationAgentRun {
  id: string;
  evaluationId: string;
  slotKey: string;
  agentTitle: string;
  archetype?: AgentArchetype;
  dimension: RuleDimension;
  isSynthesizer: boolean;
  roundNumber?: number;
  modelUsed: string;
  providerUsed: string;
  status: string;
  score?: number;
  verdict?: string;
  findingsMarkdown: string;
  reasoningText?: string;
  riskFlags: string[];
  appliedRules: AppliedRuleTrace[];
  appliedConcerns?: AppliedConcernTrace[];
  durationMs: number;
}

export interface EvaluationRun {
  id: string;
  orgId: string;
  procurementId: string;
  companyId: string;
  companyName?: string;
  requestedTeamTemplateId?: string;
  status: "PENDING" | "IN_PROGRESS" | "COMPLETED" | "FAILED";
  workerId?: string;
  attemptCount: number;
  debateRoundsExecuted?: number;
  teamPlan?: CompiledTeamPlan;
  overallScore?: number;
  verdict?: string;
  eligibilityRecommended: boolean;
  executiveSummary?: string;
  standardizedOutput?: StandardizedEvaluationOutput;
  riskFlags: string[];
  steeringNotes?: string[];
  extraPrompt?: string;
  fullReportMarkdown?: string;
  scannedSources?: ScannedSource[];
  reportFileId?: string;
  errorMessage?: string;
  createdAt: string;
  completedAt?: string;
  agentRuns?: EvaluationAgentRun[];
}

export interface ProcurementFile {
  id: string;
  orgId: string;
  procurementId: string;
  companyId?: string;
  evaluationId?: string;
  fileName: string;
  mimeType: string;
  sizeBytes: number;
  category: string;
  uploadedBy: string;
  createdAt: string;
}

export interface CompanyNote {
  id: string;
  orgId: string;
  procurementId: string;
  companyId: string;
  authorId: string;
  authorName: string;
  content: string;
  stageAtNote: ProcurementStage;
  attachmentFileIds: string[];
  attachments?: ProcurementFile[];
  createdAt: string;
}

export interface ScheduledMeeting {
  id: string;
  orgId: string;
  procurementId: string;
  companyId?: string;
  companyName?: string;
  title: string;
  agenda: string;
  meetingLink: string;
  location: string;
  startTime: string;
  endTime: string;
  attendees: string[];
  status: string;
}

export interface ShareLink {
  id: string;
  orgId: string;
  procurementId: string;
  token: string;
  label: string;
  expiresAt?: string;
  allowDownload: boolean;
  includeCompanyScores: boolean;
  exposedFileIds: string[];
  accessCount: number;
  revoked: boolean;
  createdAt: string;
}

export interface ModelConfig {
  id: string;
  orgId: string;
  name: string;
  provider: string;
  baseUrl?: string;
  apiKey?: string;
  hasApiKey: boolean;
  modelId: string;
  temperature?: number;
  reasoningEffort?: "none" | "low" | "medium" | "high" | string;
  costTier?: "system1_probability" | "fast_economy" | "balanced" | "deep_thinking" | string;
  sortOrder: number;
  enabled: boolean;
  isBuiltin: boolean;
}

export interface ProviderDefinition {
  id: string;
  name: string;
  category: "builtin" | "decision" | "api" | "cli";
  defaultBaseUrl?: string;
  supportedModels?: string[];
}

export interface SSRInitialState {
  url: string;
  clientPortalUrl: string;
  theme?: "light" | "sand" | "nordic" | "dark" | "obsidian";
  authConfig: AuthConfig;
  session: SessionEnvelope | null;
  clients?: Client[];
  dashboard: DashboardOverview | null;
}
