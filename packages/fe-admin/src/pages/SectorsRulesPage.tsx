import React, { useEffect, useState } from "react";
import { Copy, FolderKanban, Layers, Pencil, Plus, ShieldAlert, Trash2, Users, X } from "lucide-react";
import { apiRequest } from "../api/client";
import { ConditionBuilder, formatConditionSummary } from "../components/ConditionBuilder";
import { useI18n } from "../i18n";
import {
  CORE_RULE_DOMAINS,
  type AuditConcern,
  type BaseRule,
  type RuleDimension,
  type RuleGroup,
  type RuleStatement,
  type Sector,
  type SectorRule,
  type SectorTeamBinding,
  type TeamTemplate,
} from "../types";

interface Props {
  orgId: string;
  can: (action: string) => boolean;
}

export function SectorsRulesPage({ orgId, can }: Props) {
  const t = useI18n();
  const [tab, setTab] = useState<"sectors" | "groups" | "org_base">("sectors");

  const [sectors, setSectors] = useState<Sector[]>([]);
  const [ruleGroups, setRuleGroups] = useState<RuleGroup[]>([]);
  const [baseRules, setBaseRules] = useState<BaseRule[]>([]);
  const [orgConcerns, setOrgConcerns] = useState<AuditConcern[]>([]);
  const [teamTemplates, setTeamTemplates] = useState<TeamTemplate[]>([]);
  const [error, setError] = useState("");

  const [editingSector, setEditingSector] = useState<Partial<Sector> | null>(null);
  const [editingGroup, setEditingGroup] = useState<Partial<RuleGroup> | null>(null);
  const [editingBaseRule, setEditingBaseRule] = useState<Partial<BaseRule> | null>(null);
  const [editingOrgConcern, setEditingOrgConcern] = useState<Partial<AuditConcern> | null>(null);

  async function load() {
    setError("");
    try {
      const res = await apiRequest<{
        baseRules: BaseRule[];
        ruleGroups: RuleGroup[];
        orgAuditConcerns: AuditConcern[];
        sectors: Sector[];
        teamTemplates: TeamTemplate[];
      }>(`/api/orgs/${orgId}/rules-bundle`, {}, orgId);
      setBaseRules(res.baseRules || []);
      setRuleGroups(res.ruleGroups || []);
      setOrgConcerns(res.orgAuditConcerns || []);
      setSectors(res.sectors || []);
      setTeamTemplates(res.teamTemplates || []);
    } catch (err: any) {
      setError(err.message);
    }
  }

  useEffect(() => {
    load();
  }, [orgId]);

  const teamMap = new Map(teamTemplates.map((tt) => [tt.id, tt]));
  const groupMap = new Map(ruleGroups.map((rg) => [rg.id, rg]));

  function toggleId(list: string[] | undefined, id: string): string[] {
    const cur = list || [];
    return cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id];
  }

  async function saveSector(e: React.FormEvent) {
    e.preventDefault();
    if (!editingSector) return;
    setError("");
    try {
      const isEdit = Boolean(editingSector.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/sectors/${editingSector.id}` : `/api/orgs/${orgId}/sectors`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingSector) },
        orgId
      );
      setEditingSector(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function saveGroup(e: React.FormEvent) {
    e.preventDefault();
    if (!editingGroup) return;
    setError("");
    try {
      const isEdit = Boolean(editingGroup.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/rule-groups/${editingGroup.id}` : `/api/orgs/${orgId}/rule-groups`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingGroup) },
        orgId
      );
      setEditingGroup(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function saveBaseRule(e: React.FormEvent) {
    e.preventDefault();
    if (!editingBaseRule) return;
    setError("");
    try {
      const isEdit = Boolean(editingBaseRule.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/base-rules/${editingBaseRule.id}` : `/api/orgs/${orgId}/base-rules`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingBaseRule) },
        orgId
      );
      setEditingBaseRule(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function saveOrgConcern(e: React.FormEvent) {
    e.preventDefault();
    if (!editingOrgConcern) return;
    setError("");
    try {
      const isEdit = Boolean(editingOrgConcern.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/audit-concerns/${editingOrgConcern.id}` : `/api/orgs/${orgId}/audit-concerns`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingOrgConcern) },
        orgId
      );
      setEditingOrgConcern(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">Sectors, Rule Groups &amp; Layered Policies</h1>
          <p className="text-sm text-slate-400 mt-0.5">
            Define reusable <strong className="text-slate-200">Rule Groups</strong> (with optional Group &amp; Rule conditions),{" "}
            <strong className="text-slate-200">Sector rubrics &amp; attached AI Teams</strong>, and{" "}
            <strong className="text-slate-200">Layer-Stacked Audit Concerns</strong>.
          </p>
        </div>

        <div className="flex items-center gap-2">
          {tab === "sectors" && can("eval:sector:manage") && (
            <button
              onClick={() =>
                setEditingSector({
                  name: "",
                  description: "",
                  defaultTeamTemplateId: "",
                  teamBindings: [],
                  attachedRuleGroupIds: [],
                  parameters: {
                    requiredComplianceLevel: "SOC2 Type II",
                    allowedCertifications: ["SOC2 Type II", "ISO 27001"],
                    maxDebtToEquity: 1.5,
                    minRunwayMonths: 18,
                    minMarketPresenceYears: 3,
                    requiredBackingTier: "Series A+ or Profitable",
                  },
                  rules: [],
                  auditConcerns: [],
                })
              }
              className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> New Sector
            </button>
          )}
          {tab === "groups" && can("eval:rule:manageBase") && (
            <button
              onClick={() =>
                setEditingGroup({
                  name: "",
                  description: "",
                  layerScope: "REUSABLE",
                  defaultTopic: "compliance_security",
                  conditions: [],
                  rules: [
                    {
                      title: "",
                      instruction: "",
                      dimension: "compliance_security",
                      severity: "MUST_HAVE",
                      weight: 8,
                      conditions: [],
                      enabled: true,
                    },
                  ],
                  enabled: true,
                })
              }
              className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> New Rule Group
            </button>
          )}
        </div>
      </div>

      {/* Sub-navigation Tabs */}
      <div className="flex flex-wrap gap-2.5 border-b border-slate-800 pb-3">
        {[
          { id: "sectors", label: `Sectors & AI Team Bindings (${sectors.length})`, icon: Layers },
          { id: "groups", label: `Reusable Rule Groups (${ruleGroups.length})`, icon: FolderKanban },
          {
            id: "org_base",
            label: `Org Base Rules (${baseRules.length}) & Audit Concerns (${orgConcerns.length})`,
            icon: ShieldAlert,
          },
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

      {/* TAB 1: SECTORS & ATTACHED AI TEAMS */}
      {tab === "sectors" && (
        <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
          {sectors.map((sec) => {
            const defTeam = sec.defaultTeamTemplateId ? teamMap.get(sec.defaultTeamTemplateId) : null;
            return (
              <div
                key={sec.id}
                className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 flex flex-col justify-between space-y-4"
              >
                <div className="space-y-4">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div className="min-w-0 flex-1">
                      <h2 className="text-lg font-semibold text-white">{sec.name}</h2>
                      <p className="text-xs text-slate-400 mt-0.5">{sec.description}</p>
                    </div>
                    {can("eval:sector:manage") && (
                      <button
                        onClick={() => setEditingSector(JSON.parse(JSON.stringify(sec)))}
                        className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs font-medium text-white"
                      >
                        <Pencil className="h-3.5 w-3.5 text-indigo-300" /> Edit Sector
                      </button>
                    )}
                  </div>

                  {/* Attached AI Team(s) */}
                  <div className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5 space-y-2">
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-semibold text-slate-300 inline-flex items-center gap-1.5">
                        <Users className="h-3.5 w-3.5 text-indigo-400" /> Default AI Evaluation Team
                      </span>
                      <span className="font-semibold text-indigo-300">
                        {defTeam ? defTeam.name : "Inherits Org Default Team"}
                      </span>
                    </div>
                    {(sec.teamBindings || []).length > 0 && (
                      <div className="pt-2 border-t border-slate-800/80 space-y-1">
                        <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                          Conditional / Alternate Sector Teams
                        </div>
                        {(sec.teamBindings || []).map((b, i) => (
                          <div key={i} className="text-[11px] text-slate-300 flex flex-wrap items-center justify-between gap-2">
                            <span className="font-medium text-emerald-300">
                              {b.label || teamMap.get(b.teamTemplateId)?.name || b.teamTemplateId}
                            </span>
                            <span className="text-slate-400">{formatConditionSummary(b.conditions)}</span>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>

                  {/* Quantitative Thresholds */}
                  <div className="grid grid-cols-2 gap-2 text-xs">
                    <div className="rounded-lg bg-slate-950/70 border border-slate-800 p-2.5">
                      <div className="text-[10px] text-slate-500">Compliance</div>
                      <div className="text-slate-200 font-medium truncate">
                        {sec.parameters.requiredComplianceLevel || "Standard"}
                      </div>
                    </div>
                    <div className="rounded-lg bg-slate-950/70 border border-slate-800 p-2.5">
                      <div className="text-[10px] text-slate-500">Debt/Equity &amp; Runway</div>
                      <div className="text-slate-200 font-medium">
                        ≤ {sec.parameters.maxDebtToEquity}x • ≥ {sec.parameters.minRunwayMonths}m
                      </div>
                    </div>
                  </div>

                  {/* Attached Rule Groups */}
                  {(sec.attachedRuleGroupIds || []).length > 0 && (
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="text-[11px] text-slate-500">Attached Rule Groups:</span>
                      {(sec.attachedRuleGroupIds || []).map((gid) => (
                        <span
                          key={gid}
                          className="rounded-md bg-indigo-950/80 border border-indigo-800/60 px-2 py-0.5 text-[11px] text-indigo-300"
                        >
                          {groupMap.get(gid)?.name || gid}
                        </span>
                      ))}
                    </div>
                  )}

                  {/* Inline Sector Rules & Audit Concerns Summary */}
                  <div className="space-y-1.5">
                    {sec.rules?.map((sr, idx) => (
                      <div key={idx} className="text-xs text-slate-300 flex flex-wrap items-baseline gap-1.5">
                        <span className="rounded bg-slate-800 px-1.5 py-0.5 text-[10px] text-indigo-300">
                          {t.dimension(sr.dimension)}
                        </span>
                        {sr.isDealbreaker && (
                          <span className="rounded bg-rose-950 border border-rose-800 px-1.5 py-0.5 text-[10px] text-rose-300">
                            Dealbreaker
                          </span>
                        )}
                        <strong className="text-white">{sr.title}</strong>
                        {sr.conditions && sr.conditions.length > 0 && (
                          <span className="text-[10px] text-amber-300">({formatConditionSummary(sr.conditions)})</span>
                        )}
                      </div>
                    ))}
                    {(sec.auditConcerns || []).map((ac, idx) => (
                      <div key={idx} className="text-xs text-amber-300/90 flex flex-wrap items-baseline gap-1.5">
                        <span className="rounded bg-amber-950 border border-amber-800/60 px-1.5 py-0.5 text-[10px] font-semibold text-amber-300">
                          Auditor Concern
                        </span>
                        <strong className="text-white">{ac.title}:</strong>
                        <span className="text-slate-400">{ac.concern}</span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* TAB 2: REUSABLE RULE GROUPS (WITH GROUP & RULE CONDITIONS) */}
      {tab === "groups" && (
        <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
          {ruleGroups.map((rg) => (
            <div
              key={rg.id}
              className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 flex flex-col justify-between space-y-4"
            >
              <div className="space-y-3">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <h3 className="text-base font-semibold text-white">{rg.name}</h3>
                      <span
                        className={`rounded-full border px-2 py-0.5 text-[10px] font-semibold ${
                          rg.layerScope === "ORG_BASE"
                            ? "bg-emerald-950 border-emerald-800 text-emerald-300"
                            : "bg-indigo-950 border-indigo-800 text-indigo-300"
                        }`}
                      >
                        {rg.layerScope === "ORG_BASE" ? "Global Org Base Group" : "Reusable Template Pack"}
                      </span>
                    </div>
                    {rg.description && <p className="text-xs text-slate-400 mt-1">{rg.description}</p>}
                  </div>
                </div>

                <div className="rounded-xl bg-slate-950/70 border border-slate-800 px-3 py-2 text-[11px] text-slate-300">
                  <span className="text-slate-500">Group Condition: </span>
                  <strong className="text-indigo-300">{formatConditionSummary(rg.conditions)}</strong>
                </div>

                <div className="space-y-2">
                  {(rg.rules || []).map((st, idx) => (
                    <div key={idx} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 space-y-1">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <span className="text-xs font-semibold text-white">{st.title}</span>
                        <div className="flex items-center gap-1.5">
                          <span className="rounded bg-slate-900 border border-slate-800 px-1.5 py-0.5 text-[10px] text-indigo-300">
                            {t.dimension(st.dimension)}
                          </span>
                          <span className="rounded bg-slate-900 border border-slate-800 px-1.5 py-0.5 text-[10px] text-slate-300">
                            {t.priority(st.severity)}
                          </span>
                        </div>
                      </div>
                      <p className="text-[11px] text-slate-400">{st.instruction}</p>
                      {st.conditions && st.conditions.length > 0 && (
                        <div className="text-[10px] text-amber-300">
                          Rule Condition: {formatConditionSummary(st.conditions)}
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              </div>

              {can("eval:rule:manageBase") && (
                <div className="flex items-center justify-end gap-2 pt-3 border-t border-slate-800/80">
                  <button
                    type="button"
                    onClick={() =>
                      setEditingGroup({
                        ...JSON.parse(JSON.stringify(rg)),
                        id: "",
                        name: `${rg.name} (Copy)`,
                      })
                    }
                    className="inline-flex items-center gap-1 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs text-slate-200"
                  >
                    <Copy className="h-3.5 w-3.5" /> Clone
                  </button>
                  <button
                    type="button"
                    onClick={() => setEditingGroup(JSON.parse(JSON.stringify(rg)))}
                    className="inline-flex items-center gap-1 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs font-semibold text-white"
                  >
                    <Pencil className="h-3.5 w-3.5 text-indigo-300" /> Edit Group
                  </button>
                  <button
                    type="button"
                    onClick={async () => {
                      await apiRequest(`/api/orgs/${orgId}/rule-groups/${rg.id}`, { method: "DELETE" }, orgId);
                      load();
                    }}
                    className="rounded-xl bg-slate-800/80 hover:bg-rose-950 border border-slate-700 p-1.5 text-rose-400"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {/* TAB 3: LAYER 1 ORG BASE RULES & ORG AUDIT CONCERNS */}
      {tab === "org_base" && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Layer 1 Base Rules (For Researchers) */}
          <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div className="min-w-0 flex-1">
                <h2 className="text-base font-semibold text-white">Layer 1 — Org Base Rules (Researchers)</h2>
                <p className="text-xs text-slate-400 mt-0.5">
                  Organization-wide evaluation rules auto-picked by matching Domain Researchers.
                </p>
              </div>
              {can("eval:rule:manageBase") && (
                <button
                  onClick={() =>
                    setEditingBaseRule({
                      title: "",
                      instruction: "",
                      dimension: "all",
                      severity: "MUST_HAVE",
                      conditions: [],
                      priority: baseRules.length + 1,
                      enabled: true,
                    })
                  }
                  className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-3.5 py-2 text-xs font-semibold text-white"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Base Rule
                </button>
              )}
            </div>

            <div className="space-y-2.5">
              {baseRules.map((br) => (
                <div key={br.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5 space-y-1">
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-xs font-semibold text-white">{br.title}</span>
                      <span className="rounded bg-indigo-950 border border-indigo-800/60 px-2 py-0.5 text-[10px] text-indigo-300">
                        {t.dimension(br.dimension)}
                      </span>
                    </div>
                    {can("eval:rule:manageBase") && (
                      <div className="flex items-center gap-2 shrink-0">
                        <button
                          onClick={() => setEditingBaseRule({ ...br })}
                          className="text-xs text-slate-400 hover:text-white"
                        >
                          Edit
                        </button>
                        <button
                          onClick={async () => {
                            await apiRequest(`/api/orgs/${orgId}/base-rules/${br.id}`, { method: "DELETE" }, orgId);
                            load();
                          }}
                          className="text-rose-400 hover:text-rose-300"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    )}
                  </div>
                  <p className="text-xs text-slate-400">{br.instruction}</p>
                  {br.conditions && br.conditions.length > 0 && (
                    <div className="text-[10px] text-amber-300">Condition: {formatConditionSummary(br.conditions)}</div>
                  )}
                </div>
              ))}
            </div>
          </div>

          {/* Layer 1 Org Audit Concerns (For Red-Team Auditor) */}
          <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div className="min-w-0 flex-1">
                <h2 className="text-base font-semibold text-white">Layer 1 — Org Base Audit Concerns (Auditor)</h2>
                <p className="text-xs text-slate-400 mt-0.5">
                  Baseline skepticism &amp; quality guardrails stacked with Sector, Client, and Procurement concerns for the Red-Team Auditor.
                </p>
              </div>
              {can("eval:rule:manageBase") && (
                <button
                  onClick={() =>
                    setEditingOrgConcern({
                      title: "",
                      concern: "",
                      severity: "HIGH",
                      enabled: true,
                    })
                  }
                  className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-amber-600/20 hover:bg-amber-600/30 border border-amber-500/40 px-3.5 py-2 text-xs font-semibold text-amber-300"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Audit Concern
                </button>
              )}
            </div>

            <div className="space-y-2.5">
              {orgConcerns.map((oc) => (
                <div key={oc.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5 space-y-1">
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <span className="text-xs font-semibold text-white">{oc.title}</span>
                      <span className="rounded bg-amber-950 border border-amber-800/60 px-2 py-0.5 text-[10px] text-amber-300">
                        {t.priority(oc.severity)}
                      </span>
                    </div>
                    {can("eval:rule:manageBase") && (
                      <div className="flex items-center gap-2 shrink-0">
                        <button
                          onClick={() => setEditingOrgConcern({ ...oc })}
                          className="text-xs text-slate-400 hover:text-white"
                        >
                          Edit
                        </button>
                        <button
                          onClick={async () => {
                            await apiRequest(`/api/orgs/${orgId}/audit-concerns/${oc.id}`, { method: "DELETE" }, orgId);
                            load();
                          }}
                          className="text-rose-400 hover:text-rose-300"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    )}
                  </div>
                  <p className="text-xs text-slate-400">{oc.concern}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* RULE GROUP MODAL */}
      {editingGroup && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveGroup}
            className="w-full max-w-3xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[92vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editingGroup.id ? "Edit Reusable Rule Group" : "Create Reusable Rule Group"}
              </h3>
              <button type="button" onClick={() => setEditingGroup(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div className="sm:col-span-2">
                <label className="block text-xs text-slate-300 mb-1">Rule Group Name *</label>
                <input
                  required
                  value={editingGroup.name || ""}
                  onChange={(e) => setEditingGroup({ ...editingGroup, name: e.target.value })}
                  placeholder="Cross-Border Data Sovereignty Pack"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Attachment Scope</label>
                <select
                  value={editingGroup.layerScope || "REUSABLE"}
                  onChange={(e) => setEditingGroup({ ...editingGroup, layerScope: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="REUSABLE">Reusable Pack (Attach Anywhere)</option>
                  <option value="ORG_BASE">Global Org Base (Always Active)</option>
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Description</label>
              <input
                value={editingGroup.description || ""}
                onChange={(e) => setEditingGroup({ ...editingGroup, description: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              />
            </div>

            <div className="rounded-xl bg-slate-950/60 border border-slate-800 p-3.5">
              <ConditionBuilder
                label="Rule Group Conditions (Optional — gates the entire group)"
                conditions={editingGroup.conditions || []}
                onChange={(next) => setEditingGroup({ ...editingGroup, conditions: next })}
              />
            </div>

            <div className="space-y-2.5 pt-2 border-t border-slate-800">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-white">Rules in Group</span>
                <button
                  type="button"
                  onClick={() =>
                    setEditingGroup({
                      ...editingGroup,
                      rules: [
                        ...(editingGroup.rules || []),
                        {
                          title: "",
                          instruction: "",
                          dimension: editingGroup.defaultTopic || "compliance_security",
                          severity: "MUST_HAVE",
                          weight: 8,
                          conditions: [],
                          enabled: true,
                        },
                      ],
                    })
                  }
                  className="text-xs text-indigo-400 hover:text-indigo-300 font-medium inline-flex items-center gap-1"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Rule to Group
                </button>
              </div>

              {(editingGroup.rules || []).map((st, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5 space-y-2.5">
                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <input
                      required
                      placeholder="Rule title"
                      value={st.title}
                      onChange={(e) => {
                        const next = [...(editingGroup.rules || [])];
                        next[idx] = { ...st, title: e.target.value };
                        setEditingGroup({ ...editingGroup, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={st.dimension}
                      onChange={(e) => {
                        const next = [...(editingGroup.rules || [])];
                        next[idx] = { ...st, dimension: e.target.value };
                        setEditingGroup({ ...editingGroup, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    >
                      <option value="all">{t.dimension("all")}</option>
                      {CORE_RULE_DOMAINS.map((d) => (
                        <option key={d.key} value={d.key}>
                          {d.label}
                        </option>
                      ))}
                    </select>
                    <div className="flex items-center gap-2">
                      <select
                        value={st.severity}
                        onChange={(e) => {
                          const next = [...(editingGroup.rules || [])];
                          next[idx] = { ...st, severity: e.target.value };
                          setEditingGroup({ ...editingGroup, rules: next });
                        }}
                        className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                      >
                        <option value="DEALBREAKER">Dealbreaker</option>
                        <option value="MUST_HAVE">Must-Have</option>
                        <option value="SCORED">Scored Criterion</option>
                        <option value="ADVISORY">Advisory</option>
                      </select>
                      <button
                        type="button"
                        onClick={() =>
                          setEditingGroup({
                            ...editingGroup,
                            rules: (editingGroup.rules || []).filter((_, i) => i !== idx),
                          })
                        }
                        className="text-rose-400 p-1"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                  <input
                    required
                    placeholder="Evaluation instruction for Domain Researcher..."
                    value={st.instruction}
                    onChange={(e) => {
                      const next = [...(editingGroup.rules || [])];
                      next[idx] = { ...st, instruction: e.target.value };
                      setEditingGroup({ ...editingGroup, rules: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                  <ConditionBuilder
                    label="Individual Rule Condition (Optional)"
                    conditions={st.conditions || []}
                    onChange={(conds) => {
                      const next = [...(editingGroup.rules || [])];
                      next[idx] = { ...st, conditions: conds };
                      setEditingGroup({ ...editingGroup, rules: next });
                    }}
                  />
                </div>
              ))}
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditingGroup(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Rule Group
              </button>
            </div>
          </form>
        </div>
      )}

      {/* BASE RULE MODAL */}
      {editingBaseRule && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form onSubmit={saveBaseRule} className="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editingBaseRule.id ? "Edit Org Base Rule" : "New Org Base Rule"}
              </h3>
              <button type="button" onClick={() => setEditingBaseRule(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Rule Title *</label>
              <input
                required
                value={editingBaseRule.title || ""}
                onChange={(e) => setEditingBaseRule({ ...editingBaseRule, title: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Target Domain</label>
                <select
                  value={editingBaseRule.dimension || "all"}
                  onChange={(e) => setEditingBaseRule({ ...editingBaseRule, dimension: e.target.value as RuleDimension })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="all">{t.dimension("all")}</option>
                  {CORE_RULE_DOMAINS.map((d) => (
                    <option key={d.key} value={d.key}>
                      {d.label}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Severity</label>
                <select
                  value={editingBaseRule.severity || "MUST_HAVE"}
                  onChange={(e) => setEditingBaseRule({ ...editingBaseRule, severity: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="DEALBREAKER">Dealbreaker</option>
                  <option value="MUST_HAVE">Must-Have</option>
                  <option value="SCORED">Scored</option>
                  <option value="ADVISORY">Advisory</option>
                </select>
              </div>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Instruction *</label>
              <textarea
                required
                rows={3}
                value={editingBaseRule.instruction || ""}
                onChange={(e) => setEditingBaseRule({ ...editingBaseRule, instruction: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              />
            </div>
            <ConditionBuilder
              conditions={editingBaseRule.conditions || []}
              onChange={(conds) => setEditingBaseRule({ ...editingBaseRule, conditions: conds })}
            />
            <div className="flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setEditingBaseRule(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Base Rule
              </button>
            </div>
          </form>
        </div>
      )}

      {/* ORG AUDIT CONCERN MODAL */}
      {editingOrgConcern && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form onSubmit={saveOrgConcern} className="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editingOrgConcern.id ? "Edit Org Audit Concern" : "New Org Base Audit Concern"}
              </h3>
              <button type="button" onClick={() => setEditingOrgConcern(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>
            <div className="grid grid-cols-3 gap-3">
              <div className="col-span-2">
                <label className="block text-xs text-slate-300 mb-1">Concern Title *</label>
                <input
                  required
                  value={editingOrgConcern.title || ""}
                  onChange={(e) => setEditingOrgConcern({ ...editingOrgConcern, title: e.target.value })}
                  placeholder="Challenge Self-Attested Security Claims"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Priority</label>
                <select
                  value={editingOrgConcern.severity || "HIGH"}
                  onChange={(e) => setEditingOrgConcern({ ...editingOrgConcern, severity: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="CRITICAL">Critical</option>
                  <option value="HIGH">High</option>
                  <option value="STANDARD">Standard</option>
                </select>
              </div>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">What should the Red-Team Auditor challenge or verify? *</label>
              <textarea
                required
                rows={3}
                value={editingOrgConcern.concern || ""}
                onChange={(e) => setEditingOrgConcern({ ...editingOrgConcern, concern: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              />
            </div>
            <div className="flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setEditingOrgConcern(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Audit Concern
              </button>
            </div>
          </form>
        </div>
      )}

      {/* SECTOR MODAL (THRESHOLDS + ATTACHED AI TEAMS + RULE GROUPS + INLINE RULES + AUDIT CONCERNS) */}
      {editingSector && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveSector}
            className="w-full max-w-3xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-5 max-h-[92vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editingSector.id ? `Configure Sector: ${editingSector.name}` : "Create Sector Rubric"}
              </h3>
              <button type="button" onClick={() => setEditingSector(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Sector Name *</label>
                <input
                  required
                  value={editingSector.name || ""}
                  onChange={(e) => setEditingSector({ ...editingSector, name: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Default AI Evaluation Team</label>
                <select
                  value={editingSector.defaultTeamTemplateId || ""}
                  onChange={(e) => setEditingSector({ ...editingSector, defaultTeamTemplateId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">Inherit Organization Default Team</option>
                  {teamTemplates.map((tt) => (
                    <option key={tt.id} value={tt.id}>
                      {tt.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Description</label>
              <input
                value={editingSector.description || ""}
                onChange={(e) => setEditingSector({ ...editingSector, description: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              />
            </div>

            {/* Optional Multiple / Conditional AI Teams on Sector */}
            <div className="rounded-xl bg-slate-950/60 border border-slate-800 p-4 space-y-3">
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-xs font-semibold text-white">
                    Conditional / Alternate AI Teams for this Sector (Optional)
                  </div>
                  <div className="text-[11px] text-slate-400">
                    Automatically upgrade or switch AI Teams when contract tier or vendor attributes match conditions.
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    const next: SectorTeamBinding = {
                      label: "Enterprise Deep-Debate Upgrade",
                      teamTemplateId: teamTemplates[0]?.id || "",
                      priority: (editingSector.teamBindings?.length || 0) + 1,
                      conditions: [{ field: "contractTier", operator: "IN", values: ["ENTERPRISE_EXECUTION"] }],
                    };
                    setEditingSector({
                      ...editingSector,
                      teamBindings: [...(editingSector.teamBindings || []), next],
                    });
                  }}
                  className="shrink-0 whitespace-nowrap text-xs text-indigo-400 hover:text-indigo-300 font-medium inline-flex items-center gap-1"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Alternate Team
                </button>
              </div>

              {(editingSector.teamBindings || []).map((b, idx) => (
                <div key={idx} className="rounded-xl bg-slate-900 border border-slate-800 p-3 space-y-2">
                  <div className="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
                    <input
                      placeholder="Binding label"
                      value={b.label}
                      onChange={(e) => {
                        const next = [...(editingSector.teamBindings || [])];
                        next[idx] = { ...b, label: e.target.value };
                        setEditingSector({ ...editingSector, teamBindings: next });
                      }}
                      className="sm:col-span-5 rounded-lg bg-slate-950 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={b.teamTemplateId}
                      onChange={(e) => {
                        const next = [...(editingSector.teamBindings || [])];
                        next[idx] = { ...b, teamTemplateId: e.target.value };
                        setEditingSector({ ...editingSector, teamBindings: next });
                      }}
                      className="sm:col-span-6 rounded-lg bg-slate-950 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    >
                      {teamTemplates.map((tt) => (
                        <option key={tt.id} value={tt.id}>
                          {tt.name}
                        </option>
                      ))}
                    </select>
                    <button
                      type="button"
                      onClick={() =>
                        setEditingSector({
                          ...editingSector,
                          teamBindings: (editingSector.teamBindings || []).filter((_, i) => i !== idx),
                        })
                      }
                      className="sm:col-span-1 text-rose-400 justify-self-end"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <ConditionBuilder
                    label="Trigger Team When"
                    conditions={b.conditions || []}
                    onChange={(conds) => {
                      const next = [...(editingSector.teamBindings || [])];
                      next[idx] = { ...b, conditions: conds };
                      setEditingSector({ ...editingSector, teamBindings: next });
                    }}
                  />
                </div>
              ))}
            </div>

            {/* Thresholds */}
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Required Compliance</label>
                <input
                  value={editingSector.parameters?.requiredComplianceLevel || ""}
                  onChange={(e) =>
                    setEditingSector({
                      ...editingSector,
                      parameters: { ...(editingSector.parameters as any), requiredComplianceLevel: e.target.value },
                    })
                  }
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Max Debt / Equity</label>
                <input
                  type="number"
                  step="0.1"
                  value={editingSector.parameters?.maxDebtToEquity ?? 1.5}
                  onChange={(e) =>
                    setEditingSector({
                      ...editingSector,
                      parameters: { ...(editingSector.parameters as any), maxDebtToEquity: Number(e.target.value) },
                    })
                  }
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Min Cash Runway (mo)</label>
                <input
                  type="number"
                  value={editingSector.parameters?.minRunwayMonths ?? 18}
                  onChange={(e) =>
                    setEditingSector({
                      ...editingSector,
                      parameters: { ...(editingSector.parameters as any), minRunwayMonths: Number(e.target.value) },
                    })
                  }
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
              </div>
            </div>

            {/* Attach Reusable Rule Groups */}
            {ruleGroups.length > 0 && (
              <div className="space-y-1.5 pt-2 border-t border-slate-800">
                <div className="text-xs font-semibold text-white">Attach Reusable Rule Groups</div>
                <div className="flex flex-wrap gap-2">
                  {ruleGroups
                    .filter((rg) => rg.layerScope !== "ORG_BASE")
                    .map((rg) => {
                      const checked = (editingSector.attachedRuleGroupIds || []).includes(rg.id);
                      return (
                        <label
                          key={rg.id}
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
                              setEditingSector({
                                ...editingSector,
                                attachedRuleGroupIds: toggleId(editingSector.attachedRuleGroupIds, rg.id),
                              })
                            }
                          />
                          {rg.name}
                        </label>
                      );
                    })}
                </div>
              </div>
            )}

            {/* Inline Sector Rules */}
            <div className="space-y-2 pt-2 border-t border-slate-800">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-white">Sector Evaluation Rules (Researchers)</span>
                <button
                  type="button"
                  onClick={() => {
                    const next: SectorRule = {
                      dimension: "compliance_security",
                      title: "",
                      instruction: "",
                      weight: 8,
                      isDealbreaker: false,
                      conditions: [],
                    };
                    setEditingSector({ ...editingSector, rules: [...(editingSector.rules || []), next] });
                  }}
                  className="text-xs text-indigo-400 hover:text-indigo-300 font-medium inline-flex items-center gap-1"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Sector Rule
                </button>
              </div>
              {(editingSector.rules || []).map((sr, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 space-y-2">
                  <div className="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
                    <input
                      required
                      placeholder="Rule title"
                      value={sr.title}
                      onChange={(e) => {
                        const next = [...(editingSector.rules || [])];
                        next[idx] = { ...sr, title: e.target.value };
                        setEditingSector({ ...editingSector, rules: next });
                      }}
                      className="sm:col-span-5 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={sr.dimension}
                      onChange={(e) => {
                        const next = [...(editingSector.rules || [])];
                        next[idx] = { ...sr, dimension: e.target.value };
                        setEditingSector({ ...editingSector, rules: next });
                      }}
                      className="sm:col-span-4 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    >
                      {CORE_RULE_DOMAINS.map((d) => (
                        <option key={d.key} value={d.key}>
                          {d.label}
                        </option>
                      ))}
                    </select>
                    <div className="sm:col-span-3 flex items-center justify-end gap-2">
                      <label className="flex items-center gap-1 text-[11px] text-rose-300 cursor-pointer">
                        <input
                          type="checkbox"
                          checked={sr.isDealbreaker}
                          onChange={(e) => {
                            const next = [...(editingSector.rules || [])];
                            next[idx] = { ...sr, isDealbreaker: e.target.checked };
                            setEditingSector({ ...editingSector, rules: next });
                          }}
                        />
                        Dealbreaker
                      </label>
                      <button
                        type="button"
                        onClick={() =>
                          setEditingSector({
                            ...editingSector,
                            rules: (editingSector.rules || []).filter((_, i) => i !== idx),
                          })
                        }
                        className="text-rose-400"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                  <input
                    required
                    placeholder="Instruction..."
                    value={sr.instruction}
                    onChange={(e) => {
                      const next = [...(editingSector.rules || [])];
                      next[idx] = { ...sr, instruction: e.target.value };
                      setEditingSector({ ...editingSector, rules: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                  <ConditionBuilder
                    label="Optional Rule Condition"
                    conditions={sr.conditions || []}
                    onChange={(conds) => {
                      const next = [...(editingSector.rules || [])];
                      next[idx] = { ...sr, conditions: conds };
                      setEditingSector({ ...editingSector, rules: next });
                    }}
                  />
                </div>
              ))}
            </div>

            {/* Sector Audit Concerns (Layer 2 -> Auditor) */}
            <div className="space-y-2 pt-2 border-t border-slate-800">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-amber-300">
                  Sector Audit Concerns (Stacked for Red-Team Auditor)
                </span>
                <button
                  type="button"
                  onClick={() =>
                    setEditingSector({
                      ...editingSector,
                      auditConcerns: [
                        ...(editingSector.auditConcerns || []),
                        { title: "", concern: "", severity: "HIGH", enabled: true },
                      ],
                    })
                  }
                  className="text-xs text-amber-400 hover:text-amber-300 font-medium inline-flex items-center gap-1"
                >
                  <Plus className="h-3.5 w-3.5" /> Add Sector Audit Concern
                </button>
              </div>
              {(editingSector.auditConcerns || []).map((ac, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 space-y-2">
                  <div className="flex items-center gap-2">
                    <input
                      required
                      placeholder="Audit concern title"
                      value={ac.title}
                      onChange={(e) => {
                        const next = [...(editingSector.auditConcerns || [])];
                        next[idx] = { ...ac, title: e.target.value };
                        setEditingSector({ ...editingSector, auditConcerns: next });
                      }}
                      className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={ac.severity || "HIGH"}
                      onChange={(e) => {
                        const next = [...(editingSector.auditConcerns || [])];
                        next[idx] = { ...ac, severity: e.target.value };
                        setEditingSector({ ...editingSector, auditConcerns: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    >
                      <option value="CRITICAL">Critical</option>
                      <option value="HIGH">High</option>
                      <option value="STANDARD">Standard</option>
                    </select>
                    <button
                      type="button"
                      onClick={() =>
                        setEditingSector({
                          ...editingSector,
                          auditConcerns: (editingSector.auditConcerns || []).filter((_, i) => i !== idx),
                        })
                      }
                      className="text-rose-400"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <input
                    required
                    placeholder="What blind spot or sector risk must the Auditor probe?"
                    value={ac.concern}
                    onChange={(e) => {
                      const next = [...(editingSector.auditConcerns || [])];
                      next[idx] = { ...ac, concern: e.target.value };
                      setEditingSector({ ...editingSector, auditConcerns: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditingSector(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Sector
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
