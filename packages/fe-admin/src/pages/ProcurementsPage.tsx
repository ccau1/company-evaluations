import React, { useEffect, useState } from "react";
import { Briefcase, ArrowRight, Layers, Plus, X, Trash2 } from "lucide-react";
import { apiRequest } from "../api/client";
import { formatLabel } from "../i18n";
import {
  CORE_RULE_DOMAINS,
  type AuditConcern,
  type Client,
  type ContractPlan,
  type Procurement,
  type ProcurementRule,
  type RuleDimension,
  type Sector,
  type TeamTemplate,
} from "../types";

interface Props {
  orgId: string;
  selectedClient: Client | null;
  onSelectClient: (clientId: string) => void;
  can: (action: string) => boolean;
  onNavigate: (path: string) => void;
}

export function ProcurementsPage({ orgId, selectedClient, onSelectClient, can, onNavigate }: Props) {
  const [procurements, setProcurements] = useState<Procurement[]>([]);
  const [clients, setClients] = useState<Client[]>([]);
  const [contracts, setContracts] = useState<ContractPlan[]>([]);
  const [sectors, setSectors] = useState<Sector[]>([]);
  const [teamTemplates, setTeamTemplates] = useState<TeamTemplate[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [creating, setCreating] = useState(false);

  const [form, setForm] = useState<Partial<Procurement>>({
    title: "",
    clientId: selectedClient?.id || "",
    contractId: "",
    defaultSectorId: "",
    budgetRangeUsd: "$500k - $1.2M ARR",
    targetCompletionDate: "2027-06-30",
    status: "ACTIVE",
    teamTemplateId: "",
    clientExpectations: "",
    rules: [],
    auditConcerns: [],
  });

  async function load() {
    setLoading(true);
    try {
      const clientFilter = selectedClient?.id;
      const [pRes, cRes, ctrRes, rBundle] = await Promise.all([
        apiRequest<Procurement[]>(
          `/api/orgs/${orgId}/procurements${clientFilter ? `?clientId=${encodeURIComponent(clientFilter)}` : ""}`,
          {},
          orgId
        ),
        apiRequest<Client[]>(`/api/orgs/${orgId}/clients`, {}, orgId),
        apiRequest<ContractPlan[]>(`/api/orgs/${orgId}/contracts`, {}, orgId),
        apiRequest<{ sectors: Sector[]; teamTemplates: TeamTemplate[] }>(`/api/orgs/${orgId}/rules-bundle`, {}, orgId),
      ]);
      setProcurements(pRes);
      setClients(cRes);
      setContracts(ctrRes);
      setSectors(rBundle.sectors || []);
      setTeamTemplates(rBundle.teamTemplates || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, [orgId, selectedClient?.id]);

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const created = await apiRequest<Procurement>(
        `/api/orgs/${orgId}/procurements`,
        {
          method: "POST",
          body: JSON.stringify(form),
        },
        orgId
      );
      setCreating(false);
      onNavigate(`/procurements/${created.id}`);
    } catch (err: any) {
      setError(err.message);
    }
  }

  function addRule() {
    const next: ProcurementRule = {
      dimension: "compliance_security",
      title: "",
      instruction: "",
      priority: "MUST_HAVE",
    };
    setForm({ ...form, rules: [...(form.rules || []), next] });
  }

  function addConcern() {
    const next: AuditConcern = {
      title: "",
      concern: "",
      severity: "HIGH",
      enabled: true,
    };
    setForm({ ...form, auditConcerns: [...(form.auditConcerns || []), next] });
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-bold text-white tracking-tight">Procurement Engagements</h1>
            {selectedClient && (
              <span className="rounded-full bg-indigo-500/15 border border-indigo-500/30 px-3 py-0.5 text-xs font-semibold text-indigo-300">
                {selectedClient.name}
              </span>
            )}
          </div>
          <p className="text-sm text-slate-400 mt-0.5">
            {selectedClient
              ? `Procurement projects, sector rubrics, candidate company evaluations, and client share links for ${selectedClient.name}.`
              : "Each procurement captures client expectations, sector rubrics, candidate company evaluations, pipeline stages, and client share links."}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2.5">
          {selectedClient && (
            <button
              type="button"
              onClick={() => onSelectClient("")}
              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 text-xs font-medium text-slate-200 transition"
            >
              <Layers className="h-3.5 w-3.5 text-indigo-300" /> View all clients
            </button>
          )}
          {can("eval:procurement:create") && (
            <button
              onClick={() => {
                setForm({
                  ...form,
                  clientId: selectedClient?.id || clients[0]?.id || "",
                  defaultSectorId: sectors[0]?.id || "",
                });
                setCreating(true);
              }}
              className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> New Procurement Project
            </button>
          )}
        </div>
      </div>

      {error && <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">{error}</div>}

      {loading ? (
        <div className="text-sm text-slate-400">Loading procurements...</div>
      ) : procurements.length === 0 ? (
        <div className="rounded-2xl bg-slate-900/50 border border-slate-800 p-12 text-center text-sm text-slate-400">
          No procurement engagements found for your visible client scope.
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
          {procurements.map((p) => (
            <button
              key={p.id}
              onClick={() => onNavigate(`/procurements/${p.id}`)}
              className="text-left rounded-2xl bg-slate-900/70 hover:bg-slate-900 border border-slate-800 hover:border-indigo-500/50 p-6 transition group flex flex-col justify-between space-y-4"
            >
              <div>
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-mono text-indigo-400 bg-indigo-500/10 border border-indigo-500/20 px-2.5 py-0.5 rounded-md">
                    {p.code}
                  </span>
                  <span className="text-[11px] rounded-full bg-emerald-500/10 border border-emerald-500/30 px-2.5 py-0.5 text-emerald-300 font-medium">
                    {formatLabel.procurementStatus(p.status)}
                  </span>
                </div>
                <h2 className="text-lg font-semibold text-white mt-3 group-hover:text-indigo-200 transition flex items-center justify-between">
                  <span>{p.title}</span>
                  <ArrowRight className="h-4 w-4 text-slate-500 group-hover:text-indigo-400 shrink-0" />
                </h2>
                <div className="text-xs text-slate-400 mt-1">
                  Client: <span className="text-slate-200 font-medium">{p.clientName || p.clientId}</span>
                  {p.defaultSectorName ? ` • Sector: ${p.defaultSectorName}` : ""}
                </div>
                {p.clientExpectations && (
                  <p className="text-xs text-slate-400 mt-3 line-clamp-2 leading-relaxed">{p.clientExpectations}</p>
                )}
              </div>

              <div className="pt-3 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
                <span>Budget: {p.budgetRangeUsd || "TBD"}</span>
                <span>{p.rules?.length || 0} client procurement rule(s) • Target {p.targetCompletionDate || "TBD"}</span>
              </div>
            </button>
          ))}
        </div>
      )}

      {creating && (
        <div className="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4">
          <form onSubmit={handleCreate} className="w-full max-w-2xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[92vh] overflow-y-auto">
            <div className="flex items-center justify-between">
              <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                <Briefcase className="h-5 w-5 text-indigo-400" /> Launch Procurement Project
              </h3>
              <button type="button" onClick={() => setCreating(false)} className="text-slate-400 hover:text-white">
                <X className="h-5 w-5" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Client *</label>
                <select
                  required
                  value={form.clientId || ""}
                  onChange={(e) => setForm({ ...form, clientId: e.target.value, contractId: "" })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  <option value="">Select client...</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>{c.name}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Contract Plan</label>
                <select
                  value={form.contractId || ""}
                  onChange={(e) => setForm({ ...form, contractId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  <option value="">Unlinked / General</option>
                  {contracts
                    .filter((ctr) => !form.clientId || ctr.clientId === form.clientId)
                    .map((ctr) => (
                      <option key={ctr.id} value={ctr.id}>{ctr.planName} ({formatLabel.contractTier(ctr.tier)})</option>
                    ))}
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Procurement Title *</label>
              <input
                required
                value={form.title || ""}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                placeholder="e.g. Cloud Security Posture & SIEM Vendor Evaluation"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Default Sector Rubric</label>
                <select
                  value={form.defaultSectorId || ""}
                  onChange={(e) => setForm({ ...form, defaultSectorId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  <option value="">General Commercial</option>
                  {sectors.map((s) => (
                    <option key={s.id} value={s.id}>{s.name}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Budget Range</label>
                <input
                  value={form.budgetRangeUsd || ""}
                  onChange={(e) => setForm({ ...form, budgetRangeUsd: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Target Date</label>
                <input
                  type="date"
                  value={form.targetCompletionDate || ""}
                  onChange={(e) => setForm({ ...form, targetCompletionDate: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Client Needs & Expectations (injected into AI Evaluation Team)</label>
              <textarea
                rows={3}
                value={form.clientExpectations || ""}
                onChange={(e) => setForm({ ...form, clientExpectations: e.target.value })}
                placeholder="Describe client SLA needs, regional residency requirements, integration expectations, and commercial dealbreakers..."
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            {/* Client/Procurement Specific Rules routed to Agent Dimensions */}
            <div className="pt-2 border-t border-slate-800 space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-slate-300">Client-Injected AI Agent Rules</span>
                <button type="button" onClick={addRule} className="text-xs text-indigo-400 hover:text-indigo-300">
                  + Add Rule
                </button>
              </div>
              {(form.rules || []).map((r, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950 border border-slate-800 p-3 space-y-2">
                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <input
                      required
                      placeholder="Rule title"
                      value={r.title}
                      onChange={(e) => {
                        const next = [...(form.rules || [])];
                        next[idx] = { ...r, title: e.target.value };
                        setForm({ ...form, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={r.dimension}
                      onChange={(e) => {
                        const next = [...(form.rules || [])];
                        next[idx] = { ...r, dimension: e.target.value as RuleDimension };
                        setForm({ ...form, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    >
                      <option value="all">{formatLabel.dimension("all")}</option>
                      {CORE_RULE_DOMAINS.map((d) => (
                        <option key={d.key} value={d.key}>{d.label}</option>
                      ))}
                    </select>
                    <div className="flex items-center gap-2">
                      <select
                        value={r.priority}
                        onChange={(e) => {
                          const next = [...(form.rules || [])];
                          next[idx] = { ...r, priority: e.target.value as any };
                          setForm({ ...form, rules: next });
                        }}
                        className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                      >
                        <option value="DEALBREAKER">{formatLabel.priority("DEALBREAKER")}</option>
                        <option value="MUST_HAVE">{formatLabel.priority("MUST_HAVE")}</option>
                        <option value="NICE_TO_HAVE">{formatLabel.priority("NICE_TO_HAVE")}</option>
                      </select>
                      <button
                        type="button"
                        onClick={() => setForm({ ...form, rules: (form.rules || []).filter((_, i) => i !== idx) })}
                        className="text-rose-400 hover:text-rose-300"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                  <input
                    required
                    placeholder="Specific instruction for the AI agent..."
                    value={r.instruction}
                    onChange={(e) => {
                      const next = [...(form.rules || [])];
                      next[idx] = { ...r, instruction: e.target.value };
                      setForm({ ...form, rules: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>

            {/* Layer 4: Procurement-Specific Audit Concerns (Red-Team Auditor) & Optional AI Team Pin */}
            <div className="pt-2 border-t border-slate-800 space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-amber-300">
                  Layer 4 — Procurement Audit Concerns (Red-Team Auditor)
                </span>
                <button type="button" onClick={addConcern} className="text-xs text-amber-400 hover:text-amber-300">
                  + Add Audit Concern
                </button>
              </div>
              {(form.auditConcerns || []).map((ac, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950 border border-slate-800 p-3 space-y-2">
                  <div className="flex items-center gap-2">
                    <input
                      required
                      placeholder="Audit concern title"
                      value={ac.title}
                      onChange={(e) => {
                        const next = [...(form.auditConcerns || [])];
                        next[idx] = { ...ac, title: e.target.value };
                        setForm({ ...form, auditConcerns: next });
                      }}
                      className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={ac.severity || "HIGH"}
                      onChange={(e) => {
                        const next = [...(form.auditConcerns || [])];
                        next[idx] = { ...ac, severity: e.target.value };
                        setForm({ ...form, auditConcerns: next });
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
                        setForm({
                          ...form,
                          auditConcerns: (form.auditConcerns || []).filter((_, i) => i !== idx),
                        })
                      }
                      className="text-rose-400"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <input
                    required
                    placeholder="Specific concern or blind spot the Auditor must challenge on this procurement..."
                    value={ac.concern}
                    onChange={(e) => {
                      const next = [...(form.auditConcerns || [])];
                      next[idx] = { ...ac, concern: e.target.value };
                      setForm({ ...form, auditConcerns: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}

              <div className="pt-1">
                <label className="block text-xs text-slate-300 mb-1">AI Evaluation Team Selection</label>
                <select
                  value={form.teamTemplateId || ""}
                  onChange={(e) => setForm({ ...form, teamTemplateId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">Auto-Select via Sector &amp; Conditional Bindings (Recommended)</option>
                  {teamTemplates.map((tt) => (
                    <option key={tt.id} value={tt.id}>
                      {tt.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="flex justify-end gap-2 pt-3">
              <button type="button" onClick={() => setCreating(false)} className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300">
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white">
                Create Procurement
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
