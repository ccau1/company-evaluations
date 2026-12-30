import React, { useEffect, useState } from "react";
import {
  Bot,
  CheckCircle2,
  Copy,
  Cpu,
  GitBranch,
  Layers,
  Pencil,
  Play,
  Plus,
  ShieldAlert,
  Sparkles,
  Trash2,
  Users,
  X,
  Zap,
} from "lucide-react";
import { apiRequest } from "../api/client";
import { useI18n } from "../i18n";
import {
  CORE_RULE_DOMAINS,
  type AgentArchetype,
  type AgentTemplate,
  type Client,
  type CompiledTeamPlan,
  type ModelConfig,
  type OrgAISettings,
  type RuleGroup,
  type Sector,
  type TeamTemplate,
  type TeamTemplateSlot,
  type TeamWorkflowMode,
} from "../types";

interface Props {
  orgId: string;
  can: (action: string) => boolean;
}

export function AITeamsPage({ orgId, can }: Props) {
  const t = useI18n();
  const [tab, setTab] = useState<"teams" | "agents" | "simulator">("teams");

  const [agentTemplates, setAgentTemplates] = useState<AgentTemplate[]>([]);
  const [teamTemplates, setTeamTemplates] = useState<TeamTemplate[]>([]);
  const [ruleGroups, setRuleGroups] = useState<RuleGroup[]>([]);
  const [sectors, setSectors] = useState<Sector[]>([]);
  const [clients, setClients] = useState<Client[]>([]);
  const [models, setModels] = useState<ModelConfig[]>([]);
  const [aiSettings, setAiSettings] = useState<OrgAISettings>({ maxAgentsPerTeam: 5, maxDebateRounds: 5 });

  const [editingAgent, setEditingAgent] = useState<Partial<AgentTemplate> | null>(null);
  const [editingTeam, setEditingTeam] = useState<Partial<TeamTemplate> | null>(null);
  const [customDomainInput, setCustomDomainInput] = useState("");
  const [error, setError] = useState("");

  // Simulator state
  const [simReq, setSimReq] = useState({
    sectorId: "",
    clientId: "",
    contractTier: "ENTERPRISE_EXECUTION",
    teamTemplateId: "",
    country: "DE",
    runwayMonths: 16,
    debtToEquity: 0.9,
    yearsInMarket: 5,
  });
  const [simPlan, setSimPlan] = useState<CompiledTeamPlan | null>(null);
  const [simLoading, setSimLoading] = useState(false);

  async function loadAll() {
    setError("");
    try {
      const [bundle, modelsRes, clientsRes] = await Promise.all([
        apiRequest<{
          sectors: Sector[];
          ruleGroups: RuleGroup[];
          agentTemplates: AgentTemplate[];
          teamTemplates: TeamTemplate[];
          aiSettings: OrgAISettings;
        }>(`/api/orgs/${orgId}/rules-bundle`, {}, orgId),
        apiRequest<{ models: ModelConfig[] }>(`/api/orgs/${orgId}/models`, {}, orgId).catch(() => ({ models: [] })),
        apiRequest<Client[]>(`/api/orgs/${orgId}/clients`, {}, orgId).catch(() => []),
      ]);
      setSectors(bundle.sectors || []);
      setRuleGroups(bundle.ruleGroups || []);
      setAgentTemplates(bundle.agentTemplates || []);
      setTeamTemplates(bundle.teamTemplates || []);
      if (bundle.aiSettings) setAiSettings(bundle.aiSettings);
      setModels(modelsRes.models || []);
      setClients(clientsRes || []);

      const defaultSec = simReq.sectorId || bundle.sectors?.[0]?.id || "";
      const defaultCli = simReq.clientId || clientsRes?.[0]?.id || "";
      setSimReq((prev) => ({ ...prev, sectorId: defaultSec, clientId: defaultCli }));
    } catch (err: any) {
      setError(err.message || "Failed to load AI teams & agent templates");
    }
  }

  useEffect(() => {
    loadAll();
  }, [orgId]);

  async function runSimulator() {
    setSimLoading(true);
    setError("");
    try {
      const plan = await apiRequest<CompiledTeamPlan>(
        `/api/orgs/${orgId}/ai-teams/simulate`,
        {
          method: "POST",
          body: JSON.stringify({
            sectorId: simReq.sectorId,
            clientId: simReq.clientId,
            contractTier: simReq.contractTier,
            teamTemplateId: simReq.teamTemplateId,
            sampleCompany: {
              name: "Simulated Vendor Corp",
              country: simReq.country,
              estimatedRunwayMonths: Number(simReq.runwayMonths),
              estimatedDebtToEquity: Number(simReq.debtToEquity),
              yearsInMarket: Number(simReq.yearsInMarket),
              complianceCertifications: ["SOC2 Type II", "ISO 27001"],
            },
          }),
        },
        orgId
      );
      setSimPlan(plan);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setSimLoading(false);
    }
  }

  useEffect(() => {
    if (tab === "simulator") {
      runSimulator();
    }
  }, [tab, simReq.sectorId, simReq.clientId, simReq.contractTier, simReq.teamTemplateId, simReq.country, simReq.runwayMonths]);

  async function saveAgent(e: React.FormEvent) {
    e.preventDefault();
    if (!editingAgent) return;
    setError("");
    try {
      const isEdit = Boolean(editingAgent.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/agent-templates/${editingAgent.id}` : `/api/orgs/${orgId}/agent-templates`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingAgent) },
        orgId
      );
      setEditingAgent(null);
      await loadAll();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function deleteAgent(id: string) {
    setError("");
    try {
      await apiRequest(`/api/orgs/${orgId}/agent-templates/${id}`, { method: "DELETE" }, orgId);
      await loadAll();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function saveTeam(e: React.FormEvent) {
    e.preventDefault();
    if (!editingTeam) return;
    setError("");
    try {
      const isEdit = Boolean(editingTeam.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/team-templates/${editingTeam.id}` : `/api/orgs/${orgId}/team-templates`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingTeam) },
        orgId
      );
      setEditingTeam(null);
      await loadAll();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function deleteTeam(id: string) {
    setError("");
    try {
      await apiRequest(`/api/orgs/${orgId}/team-templates/${id}`, { method: "DELETE" }, orgId);
      await loadAll();
    } catch (err: any) {
      setError(err.message);
    }
  }

  const agentMap = new Map(agentTemplates.map((a) => [a.id, a]));

  function toggleString(list: string[] | undefined, val: string): string[] {
    const cur = list || [];
    return cur.includes(val) ? cur.filter((x) => x !== val) : [...cur, val];
  }

  function archetypeBadgeClass(arch?: AgentArchetype): string {
    switch (arch) {
      case "DECISION_GATE":
        return "bg-cyan-950 border-cyan-700/70 text-cyan-300";
      case "COORDINATOR":
        return "bg-emerald-950 border-emerald-800 text-emerald-300";
      case "AUDITOR":
        return "bg-amber-950 border-amber-800 text-amber-300";
      default:
        return "bg-indigo-950 border-indigo-800 text-indigo-300";
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">AI Teams &amp; Agent Templates</h1>
          <p className="text-sm text-slate-400 mt-0.5">
            Compose reusable AutoGen evaluation squads (<strong className="text-cyan-300">Jev System-1 Gates</strong>,{" "}
            <strong className="text-slate-200">Researchers</strong> auto-picking layered rules,{" "}
            <strong className="text-slate-200">Red-Team Auditor</strong> checking stacked concerns, and{" "}
            <strong className="text-slate-200">Coordinator</strong>) with per-agent model &amp; thinking controls. Organization cap:{" "}
            <span className="text-indigo-300 font-semibold">≤ {aiSettings.maxAgentsPerTeam} agents</span>,{" "}
            <span className="text-indigo-300 font-semibold">≤ {aiSettings.maxDebateRounds} debate rounds</span>.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {tab === "teams" && can("eval:rule:manageBase") && (
            <button
              onClick={() => {
                const coord = agentTemplates.find((a) => a.archetype === "COORDINATOR");
                const aud = agentTemplates.find((a) => a.archetype === "AUDITOR");
                const res = agentTemplates.filter((a) => a.archetype === "RESEARCHER").slice(0, 2);
                const slots: TeamTemplateSlot[] = [
                  ...res.map((r, i) => ({
                    slotKey: r.slug || `researcher_${i + 1}`,
                    agentTemplateId: r.id,
                    isFallbackResearcher: i === 0,
                    enabled: true,
                    order: i + 1,
                  })),
                  ...(aud
                    ? [{ slotKey: "red_team_auditor", agentTemplateId: aud.id, enabled: true, order: res.length + 1 }]
                    : []),
                  ...(coord
                    ? [{ slotKey: "lead_synthesizer", agentTemplateId: coord.id, enabled: true, order: res.length + 2 }]
                    : []),
                ];
                setEditingTeam({
                  name: "Custom AutoGen Evaluation Team",
                  description: "",
                  workflowMode: "RESEARCH_AUDIT_SYNTHESIS",
                  debateRounds: 2,
                  isDefault: false,
                  slots,
                });
              }}
              className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> New AI Team Template
            </button>
          )}
          {tab === "agents" && can("eval:rule:manageBase") && (
            <button
              onClick={() =>
                setEditingAgent({
                  name: "",
                  slug: "",
                  archetype: "RESEARCHER",
                  roleFocus: "",
                  systemPromptAddon: "",
                  subscribedDomains: ["compliance_security"],
                  attachedRuleGroupIds: [],
                  defaultModelId: "",
                })
              }
              className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> New Agent Template
            </button>
          )}
        </div>
      </div>

      {/* Sub-navigation Tabs */}
      <div className="flex flex-wrap gap-2.5 border-b border-slate-800 pb-3">
        {[
          { id: "teams", label: `AI Team Templates (${teamTemplates.length})`, icon: Users },
          { id: "agents", label: `Agent Role Templates (${agentTemplates.length})`, icon: Bot },
          { id: "simulator", label: "Team & Rule Resolution Simulator", icon: Sparkles },
        ].map((item) => {
          const Icon = item.icon;
          const active = tab === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => setTab(item.id as any)}
              className={`inline-flex items-center gap-2 rounded-xl px-4 py-2 text-xs font-semibold transition ${
                active
                  ? "bg-indigo-600 text-white shadow-sm"
                  : "bg-slate-900/80 text-slate-400 hover:text-white border border-slate-800"
              }`}
            >
              <Icon className="h-3.5 w-3.5" /> {item.label}
            </button>
          );
        })}
      </div>

      {error && (
        <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">{error}</div>
      )}

      {/* TAB 1: AI TEAM TEMPLATES */}
      {tab === "teams" && (
        <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
          {teamTemplates.map((tt) => {
            const enabledSlots = (tt.slots || []).filter((s) => s.enabled).sort((a, b) => a.order - b.order);
            return (
              <div
                key={tt.id}
                className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 flex flex-col justify-between space-y-5"
              >
                <div className="space-y-4">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="space-y-1 min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <h2 className="text-base font-semibold text-white">{tt.name}</h2>
                        {tt.isDefault && (
                          <span className="rounded-full bg-emerald-950 border border-emerald-700/60 px-2.5 py-0.5 text-[10px] font-semibold text-emerald-300">
                            Org Default
                          </span>
                        )}
                      </div>
                      {tt.description && <p className="text-xs text-slate-400 leading-relaxed">{tt.description}</p>}
                    </div>
                    <span className="shrink-0 rounded-lg bg-indigo-950 border border-indigo-800/60 px-2.5 py-1 text-[11px] font-semibold text-indigo-300">
                      {enabledSlots.length} / {aiSettings.maxAgentsPerTeam} Agents
                    </span>
                  </div>

                  <div className="flex flex-wrap items-center gap-2 text-[11px]">
                    <span className="inline-flex items-center gap-1.5 rounded-lg bg-slate-950 border border-slate-800 px-2.5 py-1 text-indigo-300 font-medium">
                      <GitBranch className="h-3.5 w-3.5" /> {t.workflowMode(tt.workflowMode)}
                    </span>
                    {tt.workflowMode === "BOUNDED_DEBATE" && (
                      <span className="rounded-lg bg-amber-950/80 border border-amber-800/60 px-2.5 py-1 text-amber-300 font-medium">
                        Up to {Math.min(tt.debateRounds || 2, aiSettings.maxDebateRounds)} debate rounds
                      </span>
                    )}
                    {tt.enableGateShortCircuit && (
                      <span className="inline-flex items-center gap-1 rounded-lg bg-cyan-950/80 border border-cyan-700/70 px-2.5 py-1 text-cyan-300 font-medium">
                        <Zap className="h-3 w-3" /> Short-Circuits on Gate Dealbreaker Fail
                      </span>
                    )}
                  </div>

                  {/* Visual Slot Roster */}
                  <div className="space-y-2">
                    {enabledSlots.map((slot) => {
                      const ag = agentMap.get(slot.agentTemplateId);
                      const arch = ag?.archetype || "RESEARCHER";
                      const badgeStyle = archetypeBadgeClass(arch);
                      const resolvedModel = models.find((m) => m.id === (slot.modelOverrideId || ag?.defaultModelId));
                      const effort = slot.reasoningEffortOverride || ag?.defaultReasoningEffort || resolvedModel?.reasoningEffort;

                      return (
                        <div
                          key={slot.slotKey}
                          className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 flex flex-wrap items-center justify-between gap-2"
                        >
                          <div className="min-w-0">
                            <div className="flex flex-wrap items-center gap-2">
                              <span className={`rounded border px-1.5 py-0.5 text-[10px] font-semibold ${badgeStyle}`}>
                                {t.archetype(arch)}
                              </span>
                              <span className="text-xs font-semibold text-white">
                                {slot.titleOverride || ag?.name || slot.slotKey}
                              </span>
                              {slot.isFallbackResearcher && arch === "RESEARCHER" && (
                                <span className="text-[10px] text-slate-400">(Fallback domain catch-all)</span>
                              )}
                            </div>
                            {arch === "DECISION_GATE" && (
                              <div className="text-[11px] text-cyan-300/80 mt-1">
                                Sub-second calibrated probability check (noul / choice / score) on active dealbreakers &amp; thresholds
                              </div>
                            )}
                            {arch === "RESEARCHER" && (
                              <div className="text-[11px] text-slate-400 mt-1">
                                Auto-picks rules:{" "}
                                {((slot.domainsOverride?.length ? slot.domainsOverride : ag?.subscribedDomains) || [])
                                  .map((d) => t.dimension(d))
                                  .join(", ") || "All Domains"}
                              </div>
                            )}
                            {arch === "AUDITOR" && (
                              <div className="text-[11px] text-slate-400 mt-1">
                                Challenges Researcher drafts against stacked Org → Sector → Client → Procurement Audit Concerns
                              </div>
                            )}
                          </div>
                          <div className="flex flex-wrap items-center gap-1.5 shrink-0">
                            {effort && (
                              <span className="rounded bg-slate-900 border border-slate-800 px-2 py-0.5 text-[10px] text-slate-300">
                                {t.reasoningEffort(effort)}
                              </span>
                            )}
                            {resolvedModel && (
                              <span className="rounded bg-slate-900 border border-slate-700 px-2 py-0.5 text-[10px] font-mono text-indigo-300">
                                {resolvedModel.name}
                              </span>
                            )}
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>

                {can("eval:rule:manageBase") && (
                  <div className="flex flex-wrap items-center justify-end gap-2 pt-3 border-t border-slate-800/80">
                    <button
                      type="button"
                      onClick={() =>
                        setEditingTeam({
                          ...tt,
                          id: "",
                          name: `${tt.name} (Copy)`,
                          isDefault: false,
                        })
                      }
                      className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs text-slate-200"
                    >
                      <Copy className="h-3.5 w-3.5" /> Clone Template
                    </button>
                    <button
                      type="button"
                      onClick={() => setEditingTeam(JSON.parse(JSON.stringify(tt)))}
                      className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs font-semibold text-white"
                    >
                      <Pencil className="h-3.5 w-3.5 text-indigo-300" /> Configure Team
                    </button>
                    {!tt.isDefault && teamTemplates.length > 1 && (
                      <button
                        type="button"
                        onClick={() => deleteTeam(tt.id)}
                        className="rounded-xl bg-slate-800/80 hover:bg-rose-950 border border-slate-700 p-1.5 text-rose-400"
                        title="Delete team template"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* TAB 2: REUSABLE AGENT ROLE TEMPLATES */}
      {tab === "agents" && (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
          {agentTemplates.map((ag) => {
            const badgeStyle = archetypeBadgeClass(ag.archetype);
            const defModel = models.find((m) => m.id === ag.defaultModelId);

            return (
              <div
                key={ag.id}
                className="rounded-2xl bg-slate-900/70 border border-slate-800 p-5 flex flex-col justify-between space-y-4"
              >
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <span className={`inline-block rounded-md border px-2 py-0.5 text-[10px] font-semibold ${badgeStyle}`}>
                        {t.archetype(ag.archetype)}
                      </span>
                      <h3 className="text-base font-semibold text-white mt-1.5">{ag.name}</h3>
                    </div>
                  </div>

                  <p className="text-xs text-slate-400 leading-relaxed">{ag.roleFocus}</p>

                  {(ag.archetype === "RESEARCHER" || ag.archetype === "DECISION_GATE") && (
                    <div className="space-y-1.5">
                      <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                        Subscribed Rule Domains
                      </div>
                      <div className="flex flex-wrap gap-1.5">
                        {(ag.subscribedDomains || []).map((d) => (
                          <span
                            key={d}
                            className="rounded-md bg-slate-950 border border-slate-800 px-2 py-0.5 text-[11px] text-indigo-300"
                          >
                            {t.dimension(d)}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}

                  {ag.archetype === "AUDITOR" && (
                    <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-2.5 text-[11px] text-slate-400">
                      Automatically consumes <strong className="text-slate-200">4-Layer Stacked Audit Concerns</strong> (Org → Sector → Client → Procurement) + active Dealbreakers.
                    </div>
                  )}

                  <div className="text-[11px] text-slate-400 space-y-1">
                    <div>
                      Preferred Model:{" "}
                      <span className="font-mono text-slate-200">
                        {defModel ? defModel.name : "Org Default / Inherited"}
                      </span>
                    </div>
                    <div>
                      Thinking Profile:{" "}
                      <span className="text-indigo-300 font-medium">
                        {ag.defaultReasoningEffort
                          ? t.reasoningEffort(ag.defaultReasoningEffort)
                          : "Inherit Model Default"}
                      </span>
                    </div>
                  </div>
                </div>

                {can("eval:rule:manageBase") && (
                  <div className="flex items-center justify-end gap-2 pt-3 border-t border-slate-800/80">
                    <button
                      type="button"
                      onClick={() =>
                        setEditingAgent({
                          ...ag,
                          id: "",
                          slug: "",
                          name: `${ag.name} (Copy)`,
                        })
                      }
                      className="inline-flex items-center gap-1 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-700 px-2.5 py-1.5 text-xs text-slate-200"
                    >
                      <Copy className="h-3 w-3" /> Clone
                    </button>
                    <button
                      type="button"
                      onClick={() => setEditingAgent({ ...ag })}
                      className="inline-flex items-center gap-1 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-700 px-2.5 py-1.5 text-xs font-medium text-white"
                    >
                      <Pencil className="h-3 w-3 text-indigo-300" /> Edit
                    </button>
                    <button
                      type="button"
                      onClick={() => deleteAgent(ag.id)}
                      className="rounded-lg bg-slate-800/80 hover:bg-rose-950 border border-slate-700 p-1.5 text-rose-400"
                      title="Delete agent template"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* TAB 3: LIVE TEAM & LAYERED RULE SIMULATOR */}
      {tab === "simulator" && (
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
          <div className="lg:col-span-4 rounded-2xl bg-slate-900/70 border border-slate-800 p-5 space-y-4 h-fit">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold text-white flex items-center gap-2">
                <Sparkles className="h-4 w-4 text-indigo-400" /> Simulation Context
              </h2>
              <button
                type="button"
                onClick={runSimulator}
                disabled={simLoading}
                className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-3 py-1.5 text-xs font-semibold text-white"
              >
                <Play className="h-3 w-3" /> Simulate
              </button>
            </div>

            <div className="space-y-3 text-xs">
              <div>
                <label className="block text-slate-400 mb-1">Sector (Layer 2)</label>
                <select
                  value={simReq.sectorId}
                  onChange={(e) => setSimReq({ ...simReq, sectorId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">General Commercial (No Sector)</option>
                  {sectors.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-slate-400 mb-1">Client (Layer 3 Standing Rules &amp; Concerns)</label>
                <select
                  value={simReq.clientId}
                  onChange={(e) => setSimReq({ ...simReq, clientId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">None</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-slate-400 mb-1">Contract Tier (Condition Trigger)</label>
                <select
                  value={simReq.contractTier}
                  onChange={(e) => setSimReq({ ...simReq, contractTier: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="ENTERPRISE_EXECUTION">{t.contractTier("ENTERPRISE_EXECUTION")}</option>
                  <option value="GROWTH">{t.contractTier("GROWTH")}</option>
                  <option value="ADVISORY">{t.contractTier("ADVISORY")}</option>
                </select>
              </div>

              <div>
                <label className="block text-slate-400 mb-1">AI Team Override (Optional)</label>
                <select
                  value={simReq.teamTemplateId}
                  onChange={(e) => setSimReq({ ...simReq, teamTemplateId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">Auto-Select from Sector &amp; Conditions</option>
                  {teamTemplates.map((tt) => (
                    <option key={tt.id} value={tt.id}>
                      {tt.name}
                    </option>
                  ))}
                </select>
              </div>

              <div className="pt-2 border-t border-slate-800 grid grid-cols-2 gap-2.5">
                <div>
                  <label className="block text-slate-400 mb-1">Vendor Country</label>
                  <input
                    value={simReq.country}
                    onChange={(e) => setSimReq({ ...simReq, country: e.target.value })}
                    className="w-full rounded-xl bg-slate-950 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
                <div>
                  <label className="block text-slate-400 mb-1">Cash Runway (mo)</label>
                  <input
                    type="number"
                    value={simReq.runwayMonths}
                    onChange={(e) => setSimReq({ ...simReq, runwayMonths: Number(e.target.value) })}
                    className="w-full rounded-xl bg-slate-950 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              </div>
            </div>
          </div>

          <div className="lg:col-span-8 space-y-4">
            {!simPlan ? (
              <div className="rounded-2xl bg-slate-900/50 border border-slate-800 p-8 text-center text-xs text-slate-400">
                Select context on the left to preview the compiled AutoGen team, per-agent models, and stacked rules &amp; audit concerns.
              </div>
            ) : (
              <>
                <div className="rounded-2xl bg-slate-900/80 border border-slate-800 p-5 space-y-2">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <div className="text-xs text-indigo-300 font-semibold">{simPlan.teamSelectionReason}</div>
                      <h3 className="text-lg font-bold text-white">{simPlan.blueprintName}</h3>
                    </div>
                    <div className="flex flex-wrap items-center gap-2 text-xs">
                      <span className="rounded-lg bg-indigo-950 border border-indigo-800/60 px-2.5 py-1 text-indigo-300 font-semibold">
                        {t.workflowMode(simPlan.workflowMode)}
                      </span>
                      {simPlan.enableGateShortCircuit && (
                        <span className="inline-flex items-center gap-1 rounded-lg bg-cyan-950 border border-cyan-700/70 px-2.5 py-1 text-cyan-300 font-semibold">
                          <Zap className="h-3 w-3" /> Gate Short-Circuit Active
                        </span>
                      )}
                      <span className="rounded-lg bg-slate-950 border border-slate-800 px-2.5 py-1 text-slate-300">
                        {simPlan.totalAgents} / {simPlan.maxAgentsCap} agents
                      </span>
                    </div>
                  </div>
                </div>

                {/* Stage 0 — System-1 Probability Gatekeepers */}
                {simPlan.gates && simPlan.gates.length > 0 && (
                  <div className="space-y-3">
                    <div className="text-xs font-semibold uppercase tracking-wider text-cyan-300">
                      Stage 0 — System-1 Probability Gatekeepers ({simPlan.gates.length})
                    </div>
                    {simPlan.gates.map((gt) => (
                      <div key={gt.slotKey} className="rounded-2xl bg-slate-900/70 border border-cyan-700/50 p-4 space-y-2.5">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <span className="rounded bg-cyan-950 border border-cyan-700/70 px-2 py-0.5 text-[10px] font-semibold text-cyan-300">
                              {t.archetype("DECISION_GATE")}
                            </span>
                            <span className="text-sm font-semibold text-white">{gt.agentTitle}</span>
                          </div>
                          <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                            {gt.resolvedCostTier && (
                              <span className="rounded bg-cyan-950/80 border border-cyan-700/60 px-2 py-0.5 text-[10px] text-cyan-200">
                                {t.costTier(gt.resolvedCostTier)}
                              </span>
                            )}
                            {gt.resolvedReasoningEffort && (
                              <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-slate-300">
                                {t.reasoningEffort(gt.resolvedReasoningEffort)}
                              </span>
                            )}
                            <span className="font-mono text-emerald-300">
                              {gt.resolvedModelName} ({t.modelSource(gt.modelResolutionSource)})
                            </span>
                          </div>
                        </div>
                        <div className="text-xs text-cyan-200/80">
                          Evaluates {gt.appliedRules.length} active rule(s) as calibrated <code className="font-mono">noul</code> /{" "}
                          <code className="font-mono">choice</code> / <code className="font-mono">score</code> probability questions before invoking System-2 LLMs.
                        </div>
                      </div>
                    ))}
                  </div>
                )}

                {/* Researchers */}
                <div className="space-y-3">
                  <div className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                    Stage 1 — Domain Researchers ({simPlan.specialists.length})
                  </div>
                  {simPlan.specialists.map((sp) => (
                    <div key={sp.slotKey} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-4 space-y-2.5">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex items-center gap-2">
                          <span className="rounded bg-indigo-950 border border-indigo-800 px-2 py-0.5 text-[10px] font-semibold text-indigo-300">
                            {t.archetype("RESEARCHER")}
                          </span>
                          <span className="text-sm font-semibold text-white">{sp.agentTitle}</span>
                        </div>
                        <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                          {sp.resolvedCostTier && (
                            <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-slate-300">
                              {t.costTier(sp.resolvedCostTier)}
                            </span>
                          )}
                          {sp.resolvedReasoningEffort && (
                            <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-indigo-300">
                              {t.reasoningEffort(sp.resolvedReasoningEffort)}
                            </span>
                          )}
                          <span className="font-mono text-emerald-300">
                            {sp.resolvedModelName} ({t.modelSource(sp.modelResolutionSource)})
                          </span>
                        </div>
                      </div>
                      <div className="space-y-1">
                        {sp.appliedRules.map((r, idx) => (
                          <div key={idx} className="text-xs text-slate-300 flex flex-wrap items-baseline gap-1.5">
                            <span className="rounded bg-slate-950 border border-slate-800 px-1.5 py-0.5 text-[10px] font-semibold text-indigo-300">
                              {t.layer(r.layer)}
                              {r.groupName ? ` • ${r.groupName}` : ""}
                            </span>
                            {r.isDealbreaker && (
                              <span className="rounded bg-rose-950 border border-rose-800 px-1.5 py-0.5 text-[10px] font-semibold text-rose-300">
                                Dealbreaker
                              </span>
                            )}
                            <strong className="text-white">{r.title}:</strong>
                            <span className="text-slate-400">{r.instruction}</span>
                          </div>
                        ))}
                      </div>
                    </div>
                  ))}
                </div>

                {/* Red-Team Auditor */}
                {simPlan.auditors && simPlan.auditors.length > 0 && (
                  <div className="space-y-3">
                    <div className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                      Stage 2 — Red-Team Auditor (Layer-Stacked Audit Concerns)
                    </div>
                    {simPlan.auditors.map((aud) => (
                      <div key={aud.slotKey} className="rounded-2xl bg-slate-900/70 border border-amber-800/40 p-4 space-y-2.5">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <span className="rounded bg-amber-950 border border-amber-800 px-2 py-0.5 text-[10px] font-semibold text-amber-300">
                              {t.archetype("AUDITOR")}
                            </span>
                            <span className="text-sm font-semibold text-white">{aud.agentTitle}</span>
                          </div>
                          <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                            {aud.resolvedCostTier && (
                              <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-slate-300">
                                {t.costTier(aud.resolvedCostTier)}
                              </span>
                            )}
                            {aud.resolvedReasoningEffort && (
                              <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-amber-300">
                                {t.reasoningEffort(aud.resolvedReasoningEffort)}
                              </span>
                            )}
                            <span className="font-mono text-emerald-300">
                              {aud.resolvedModelName} ({t.modelSource(aud.modelResolutionSource)})
                            </span>
                          </div>
                        </div>
                        <div className="space-y-1">
                          {(aud.appliedConcerns || []).length === 0 ? (
                            <div className="text-xs text-slate-500">No stacked audit concerns configured yet.</div>
                          ) : (
                            (aud.appliedConcerns || []).map((c, idx) => (
                              <div key={idx} className="text-xs text-slate-300 flex flex-wrap items-baseline gap-1.5">
                                <span className="rounded bg-amber-950/70 border border-amber-800/60 px-1.5 py-0.5 text-[10px] font-semibold text-amber-300">
                                  {t.layer(c.layer)} • {t.priority(c.severity)}
                                </span>
                                <strong className="text-white">{c.title}:</strong>
                                <span className="text-slate-400">{c.concern}</span>
                              </div>
                            ))
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                )}

                {/* Coordinator */}
                <div className="space-y-2">
                  <div className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                    Final Stage — Lead Coordinator
                  </div>
                  <div className="rounded-2xl bg-slate-900/70 border border-emerald-800/40 p-4 flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <span className="rounded bg-emerald-950 border border-emerald-800 px-2 py-0.5 text-[10px] font-semibold text-emerald-300">
                        {t.archetype("COORDINATOR")}
                      </span>
                      <span className="text-sm font-semibold text-white">{simPlan.synthesizer.agentTitle}</span>
                    </div>
                    <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                      {simPlan.synthesizer.resolvedCostTier && (
                        <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-slate-300">
                          {t.costTier(simPlan.synthesizer.resolvedCostTier)}
                        </span>
                      )}
                      {simPlan.synthesizer.resolvedReasoningEffort && (
                        <span className="rounded bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] text-emerald-300">
                          {t.reasoningEffort(simPlan.synthesizer.resolvedReasoningEffort)}
                        </span>
                      )}
                      <span className="font-mono text-emerald-300">
                        {simPlan.synthesizer.resolvedModelName} ({t.modelSource(simPlan.synthesizer.modelResolutionSource)})
                      </span>
                    </div>
                  </div>
                </div>
              </>
            )}
          </div>
        </div>
      )}

      {/* AGENT TEMPLATE MODAL */}
      {editingAgent && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveAgent}
            className="w-full max-w-xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[90vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editingAgent.id ? "Edit Agent Role Template" : "Create Agent Role Template"}
              </h3>
              <button type="button" onClick={() => setEditingAgent(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Agent Role Name *</label>
                <input
                  required
                  value={editingAgent.name || ""}
                  onChange={(e) => setEditingAgent({ ...editingAgent, name: e.target.value })}
                  placeholder="Supply Chain & ESG Researcher"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">AutoGen Role Archetype *</label>
                <select
                  value={editingAgent.archetype || "RESEARCHER"}
                  onChange={(e) => setEditingAgent({ ...editingAgent, archetype: e.target.value as AgentArchetype })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  <option value="DECISION_GATE">{t.archetype("DECISION_GATE")} (Sub-cent Jev probability gatekeeper)</option>
                  <option value="RESEARCHER">{t.archetype("RESEARCHER")} (Picks up domain rules)</option>
                  <option value="AUDITOR">{t.archetype("AUDITOR")} (Checks stacked audit concerns)</option>
                  <option value="COORDINATOR">{t.archetype("COORDINATOR")} (Final synthesis &amp; dossier)</option>
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Role Focus &amp; Evaluation Lens *</label>
              <textarea
                required
                rows={2}
                value={editingAgent.roleFocus || ""}
                onChange={(e) => setEditingAgent({ ...editingAgent, roleFocus: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Default Preferred Model</label>
                <select
                  value={editingAgent.defaultModelId || ""}
                  onChange={(e) => setEditingAgent({ ...editingAgent, defaultModelId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">Inherit Organization Default Model</option>
                  {models.map((m) => (
                    <option key={m.id} value={m.id}>
                      {m.name} ({m.provider})
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Default Thinking / Reasoning Effort</label>
                <select
                  value={editingAgent.defaultReasoningEffort || ""}
                  onChange={(e) => setEditingAgent({ ...editingAgent, defaultReasoningEffort: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">Inherit Model Default</option>
                  <option value="none">{t.reasoningEffort("none")}</option>
                  <option value="low">{t.reasoningEffort("low")}</option>
                  <option value="medium">{t.reasoningEffort("medium")}</option>
                  <option value="high">{t.reasoningEffort("high")}</option>
                </select>
              </div>
            </div>

            {(editingAgent.archetype === "RESEARCHER" || editingAgent.archetype === "DECISION_GATE") && (
              <>
                <div className="space-y-2 pt-2 border-t border-slate-800">
                  <div className="text-xs font-semibold text-slate-300">
                    Subscribed Rule Domains (automatically picks up matching rules from all 4 layers)
                  </div>
                  <div className="flex flex-wrap gap-2">
                    {[{ key: "all", label: "All Domains" }, ...CORE_RULE_DOMAINS].map((dom) => {
                      const checked = (editingAgent.subscribedDomains || []).includes(dom.key);
                      return (
                        <label
                          key={dom.key}
                          className={`inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs cursor-pointer ${
                            checked
                              ? "bg-indigo-600/20 border-indigo-500/40 text-indigo-200"
                              : "bg-slate-950 border-slate-800 text-slate-400"
                          }`}
                        >
                          <input
                            type="checkbox"
                            className="hidden"
                            checked={checked}
                            onChange={() =>
                              setEditingAgent({
                                ...editingAgent,
                                subscribedDomains: toggleString(editingAgent.subscribedDomains, dom.key),
                              })
                            }
                          />
                          {dom.label}
                        </label>
                      );
                    })}
                  </div>
                  <div className="flex items-center gap-2 pt-1">
                    <input
                      value={customDomainInput}
                      onChange={(e) => setCustomDomainInput(e.target.value)}
                      placeholder="Add custom domain tag (e.g. supply_chain)..."
                      className="flex-1 rounded-lg bg-slate-950 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <button
                      type="button"
                      onClick={() => {
                        const slug = customDomainInput.trim().toLowerCase().replace(/[^a-z0-9_-]+/g, "_");
                        if (!slug) return;
                        if (!(editingAgent.subscribedDomains || []).includes(slug)) {
                          setEditingAgent({
                            ...editingAgent,
                            subscribedDomains: [...(editingAgent.subscribedDomains || []), slug],
                          });
                        }
                        setCustomDomainInput("");
                      }}
                      className="rounded-lg bg-slate-800 px-3 py-1.5 text-xs text-slate-200"
                    >
                      Add Tag
                    </button>
                  </div>
                </div>

                {ruleGroups.length > 0 && (
                  <div className="space-y-1.5 pt-2 border-t border-slate-800">
                    <div className="text-xs font-semibold text-slate-300">
                      Directly Attached Rule Groups (always included for this agent role)
                    </div>
                    <div className="space-y-1 max-h-28 overflow-y-auto">
                      {ruleGroups.map((rg) => (
                        <label key={rg.id} className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                          <input
                            type="checkbox"
                            checked={(editingAgent.attachedRuleGroupIds || []).includes(rg.id)}
                            onChange={() =>
                              setEditingAgent({
                                ...editingAgent,
                                attachedRuleGroupIds: toggleString(editingAgent.attachedRuleGroupIds, rg.id),
                              })
                            }
                          />
                          {rg.name}
                        </label>
                      ))}
                    </div>
                  </div>
                )}
              </>
            )}

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditingAgent(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Agent Template
              </button>
            </div>
          </form>
        </div>
      )}

      {/* AI TEAM TEMPLATE MODAL */}
      {editingTeam && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveTeam}
            className="w-full max-w-3xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[92vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editingTeam.id ? "Configure AI Team Template" : "Create AI Team Template"}
              </h3>
              <button type="button" onClick={() => setEditingTeam(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Team Template Name *</label>
                <input
                  required
                  value={editingTeam.name || ""}
                  onChange={(e) => setEditingTeam({ ...editingTeam, name: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">AutoGen Workflow Mode *</label>
                <select
                  value={editingTeam.workflowMode || "RESEARCH_AUDIT_SYNTHESIS"}
                  onChange={(e) =>
                    setEditingTeam({ ...editingTeam, workflowMode: e.target.value as TeamWorkflowMode })
                  }
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="RESEARCH_AUDIT_SYNTHESIS">{t.workflowMode("RESEARCH_AUDIT_SYNTHESIS")}</option>
                  <option value="BOUNDED_DEBATE">{t.workflowMode("BOUNDED_DEBATE")}</option>
                  <option value="PARALLEL_SYNTHESIS">{t.workflowMode("PARALLEL_SYNTHESIS")}</option>
                </select>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 items-end">
              <div className="sm:col-span-2">
                <label className="block text-xs text-slate-300 mb-1">Description</label>
                <input
                  value={editingTeam.description || ""}
                  onChange={(e) => setEditingTeam({ ...editingTeam, description: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
              </div>
              {editingTeam.workflowMode === "BOUNDED_DEBATE" && (
                <div>
                  <label className="block text-xs text-slate-300 mb-1">
                    Max Debate Rounds (1–{aiSettings.maxDebateRounds})
                  </label>
                  <input
                    type="number"
                    min={1}
                    max={aiSettings.maxDebateRounds}
                    value={editingTeam.debateRounds || 2}
                    onChange={(e) => setEditingTeam({ ...editingTeam, debateRounds: Number(e.target.value) })}
                    className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                  />
                </div>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-6 pt-1">
              <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                <input
                  type="checkbox"
                  checked={Boolean(editingTeam.isDefault)}
                  onChange={(e) => setEditingTeam({ ...editingTeam, isDefault: e.target.checked })}
                />
                Set as Organization Default Team
              </label>
              <label className="flex items-center gap-2 text-xs text-cyan-200 cursor-pointer">
                <input
                  type="checkbox"
                  checked={Boolean(editingTeam.enableGateShortCircuit)}
                  onChange={(e) => setEditingTeam({ ...editingTeam, enableGateShortCircuit: e.target.checked })}
                />
                Short-circuit System-2 LLM calls when a System-1 Probability Gate detects a high-confidence Dealbreaker failure
              </label>
            </div>

            <div className="space-y-2.5 pt-2 border-t border-slate-800">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-white">
                  Team Agent Slots ({(editingTeam.slots || []).filter((s) => s.enabled).length} /{" "}
                  {aiSettings.maxAgentsPerTeam} enabled — requires 1 Coordinator + ≥1 Researcher)
                </span>
                <button
                  type="button"
                  onClick={() => {
                    const firstAg = agentTemplates[0];
                    if (!firstAg) return;
                    const nextOrder = (editingTeam.slots?.length || 0) + 1;
                    setEditingTeam({
                      ...editingTeam,
                      slots: [
                        ...(editingTeam.slots || []),
                        {
                          slotKey: `slot_${nextOrder}_${Date.now().toString().slice(-3)}`,
                          agentTemplateId: firstAg.id,
                          enabled: true,
                          order: nextOrder,
                        },
                      ],
                    });
                  }}
                  className="text-xs text-indigo-400 hover:text-indigo-300 font-medium inline-flex items-center gap-1"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Agent Slot
                </button>
              </div>

              <div className="space-y-2">
                {(editingTeam.slots || []).map((slot, idx) => {
                  const ag = agentMap.get(slot.agentTemplateId);
                  return (
                    <div
                      key={idx}
                      className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 grid grid-cols-1 sm:grid-cols-12 gap-2 items-center"
                    >
                      <div className="sm:col-span-4 flex items-center gap-2">
                        <input
                          type="checkbox"
                          checked={slot.enabled}
                          onChange={(e) => {
                            const next = [...(editingTeam.slots || [])];
                            next[idx] = { ...slot, enabled: e.target.checked };
                            setEditingTeam({ ...editingTeam, slots: next });
                          }}
                        />
                        <select
                          value={slot.agentTemplateId}
                          onChange={(e) => {
                            const chosen = agentMap.get(e.target.value);
                            const next = [...(editingTeam.slots || [])];
                            next[idx] = {
                              ...slot,
                              agentTemplateId: e.target.value,
                              slotKey: chosen?.slug ? `${chosen.slug}_${idx + 1}` : slot.slotKey,
                            };
                            setEditingTeam({ ...editingTeam, slots: next });
                          }}
                          className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                        >
                          {agentTemplates.map((a) => (
                            <option key={a.id} value={a.id}>
                              [{t.archetype(a.archetype)}] {a.name}
                            </option>
                          ))}
                        </select>
                      </div>

                      <div className="sm:col-span-3">
                        <select
                          value={slot.modelOverrideId || ""}
                          onChange={(e) => {
                            const next = [...(editingTeam.slots || [])];
                            next[idx] = { ...slot, modelOverrideId: e.target.value };
                            setEditingTeam({ ...editingTeam, slots: next });
                          }}
                          className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                        >
                          <option value="">Inherit Agent / Org Model</option>
                          {models.map((m) => (
                            <option key={m.id} value={m.id}>
                              {m.name} ({m.provider})
                            </option>
                          ))}
                        </select>
                      </div>

                      <div className="sm:col-span-3">
                        <select
                          value={slot.reasoningEffortOverride || ""}
                          onChange={(e) => {
                            const next = [...(editingTeam.slots || [])];
                            next[idx] = { ...slot, reasoningEffortOverride: e.target.value };
                            setEditingTeam({ ...editingTeam, slots: next });
                          }}
                          className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                        >
                          <option value="">Inherit Thinking Effort</option>
                          <option value="none">{t.reasoningEffort("none")}</option>
                          <option value="low">{t.reasoningEffort("low")}</option>
                          <option value="medium">{t.reasoningEffort("medium")}</option>
                          <option value="high">{t.reasoningEffort("high")}</option>
                        </select>
                      </div>

                      <div className="sm:col-span-2 flex items-center justify-end gap-2">
                        {ag?.archetype === "RESEARCHER" && (
                          <label className="flex items-center gap-1 text-[11px] text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              checked={Boolean(slot.isFallbackResearcher)}
                              onChange={(e) => {
                                const next = (editingTeam.slots || []).map((s, i) => ({
                                  ...s,
                                  isFallbackResearcher: i === idx ? e.target.checked : false,
                                }));
                                setEditingTeam({ ...editingTeam, slots: next });
                              }}
                            />
                            Fallback
                          </label>
                        )}
                        <button
                          type="button"
                          onClick={() =>
                            setEditingTeam({
                              ...editingTeam,
                              slots: (editingTeam.slots || []).filter((_, i) => i !== idx),
                            })
                          }
                          className="text-rose-400 hover:text-rose-300 p-1"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditingTeam(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Team Template
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
