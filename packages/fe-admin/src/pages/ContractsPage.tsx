import React, { useEffect, useMemo, useState } from "react";
import { Building2, CalendarClock, FileCheck2, Lock, Pencil, Plus, Trash2, X } from "lucide-react";
import { apiRequest } from "../api/client";
import { useI18n } from "../i18n";
import type { Client, ContractPlan, ContractStatus } from "../types";

interface Props {
  orgId: string;
  selectedClient: Client | null;
  onSelectClient: (clientId: string) => void;
  scopedToClient: boolean;
  can: (action: string) => boolean;
  onNavigate: (path: string) => void;
}

const CONTRACT_STATUSES: { key: ContractStatus; label: string; badgeClass: string }[] = [
  { key: "ACTIVE", label: "Active", badgeClass: "bg-emerald-950/90 text-emerald-300 border-emerald-700/60" },
  { key: "DRAFT", label: "Draft", badgeClass: "bg-slate-800 text-slate-300 border-slate-700" },
  { key: "PAUSED", label: "Paused", badgeClass: "bg-amber-950/90 text-amber-300 border-amber-700/60" },
  { key: "EXPIRED", label: "Expired", badgeClass: "bg-rose-950/90 text-rose-300 border-rose-700/60" },
  { key: "TERMINATED", label: "Terminated", badgeClass: "bg-rose-950/60 text-rose-400 border-rose-800/60" },
];

function toDateTimeLocalValue(iso?: string): string {
  if (!iso) return "";
  if (/^\d{4}-\d{2}-\d{2}$/.test(iso)) {
    return `${iso}T09:00`;
  }
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function formatDateTimeDisplay(iso?: string): string {
  if (!iso) return "—";
  if (/^\d{4}-\d{2}-\d{2}$/.test(iso)) {
    return `${iso} 00:00`;
  }
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function computeTimeWindowBadge(startIso?: string, endIso?: string): { text: string; tone: string } | null {
  if (!endIso) return null;
  const end = new Date(endIso);
  if (Number.isNaN(end.getTime())) return null;
  const now = Date.now();
  if (startIso) {
    const start = new Date(startIso);
    if (!Number.isNaN(start.getTime()) && start.getTime() > now) {
      const daysUntil = Math.ceil((start.getTime() - now) / 86400000);
      return { text: `Starts in ${daysUntil}d`, tone: "text-sky-300 bg-sky-950/70 border-sky-800/60" };
    }
  }
  const diffDays = Math.ceil((end.getTime() - now) / 86400000);
  if (diffDays < 0) {
    return { text: `Ended ${Math.abs(diffDays)}d ago`, tone: "text-rose-300 bg-rose-950/70 border-rose-800/60" };
  }
  if (diffDays <= 30) {
    return { text: `${diffDays}d remaining`, tone: "text-amber-300 bg-amber-950/70 border-amber-800/60" };
  }
  return { text: `${diffDays}d remaining`, tone: "text-slate-400 bg-slate-900 border-slate-800" };
}

export function ContractsPage({ orgId, selectedClient, onSelectClient, scopedToClient, can, onNavigate }: Props) {
  const t = useI18n();
  const [contracts, setContracts] = useState<ContractPlan[]>([]);
  const [clients, setClients] = useState<Client[]>([]);
  const [selectedStatus, setSelectedStatus] = useState<string>("ALL");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState<Partial<ContractPlan> | null>(null);

  async function load() {
    setLoading(true);
    try {
      const [ctrRes, cliRes] = await Promise.all([
        apiRequest<ContractPlan[]>(`/api/orgs/${orgId}/contracts`, {}, orgId),
        apiRequest<Client[]>(`/api/orgs/${orgId}/clients`, {}, orgId),
      ]);
      setContracts(ctrRes || []);
      setClients(cliRes || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, [orgId]);

  const clientMap = useMemo(() => {
    const m: Record<string, string> = {};
    for (const c of clients) m[c.id] = c.name;
    return m;
  }, [clients]);

  const visibleRows = useMemo(() => {
    return contracts.filter((ctr) => {
      if (selectedClient && ctr.clientId !== selectedClient.id) return false;
      if (selectedStatus !== "ALL" && ctr.status !== selectedStatus) return false;
      return true;
    });
  }, [contracts, selectedClient, selectedStatus]);

  function openNewModal() {
    const now = new Date();
    const oneYear = new Date(now.getTime() + 365 * 86400000);
    setEditing({
      clientId: selectedClient?.id || clients[0]?.id || "",
      planName: "Enterprise Sourcing & Execution Retainer",
      tier: "ENTERPRISE_EXECUTION",
      status: "ACTIVE",
      annualValueUsd: 120000,
      maxProcurements: 10,
      maxEvaluationsPerProcurement: 20,
      includesProcurementAssistance: true,
      startDate: now.toISOString(),
      endDate: oneYear.toISOString(),
      scopeNotes: "",
    });
  }

  async function handleSave(e: React.FormEvent) {
    e.preventDefault();
    if (!editing) return;
    setError("");
    try {
      const payload = {
        ...editing,
        startDate: editing.startDate ? new Date(editing.startDate).toISOString() : "",
        endDate: editing.endDate ? new Date(editing.endDate).toISOString() : "",
      };
      const isEdit = Boolean(editing.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/contracts/${editing.id}` : `/api/orgs/${orgId}/contracts`,
        {
          method: isEdit ? "PUT" : "POST",
          body: JSON.stringify(payload),
        },
        orgId
      );
      setEditing(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function handleQuickStatusChange(contractId: string, status: ContractStatus) {
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/contracts/${contractId}/status`,
        { method: "PATCH", body: JSON.stringify({ status }) },
        orgId
      );
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function handleDelete(contractId: string) {
    setError("");
    try {
      await apiRequest(`/api/orgs/${orgId}/contracts/${contractId}`, { method: "DELETE" }, orgId);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-bold text-white tracking-tight">Contracts & Advisory Plans</h1>
            {selectedClient && (
              <span className="rounded-full bg-indigo-500/15 border border-indigo-500/30 px-3 py-0.5 text-xs font-semibold text-indigo-300">
                {selectedClient.name}
              </span>
            )}
          </div>
          <p className="text-sm text-slate-400 mt-0.5">
            {selectedClient
              ? `Contract plans, lifecycle status, start/end timestamps, and execution quotas for ${selectedClient.name}.`
              : "Manage client contract plans, lifecycle status, effective start and end timestamps, and procurement execution quotas."}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2.5">
          {scopedToClient && (
            <span className="inline-flex items-center gap-1.5 rounded-xl bg-amber-950/70 border border-amber-700/50 px-3 py-1.5 text-xs text-amber-300">
              <Lock className="h-3.5 w-3.5" /> Scoped to assigned clients
            </span>
          )}
          {can("eval:contract:manage") && (
            <button
              onClick={openNewModal}
              disabled={clients.length === 0}
              className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> New Contract / Plan
            </button>
          )}
        </div>
      </div>

      {error && (
        <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">{error}</div>
      )}

      {/* Filters Bar */}
      <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          {selectedClient ? (
            <div className="inline-flex items-center gap-2 rounded-xl bg-indigo-500/10 border border-indigo-500/30 px-3 py-1.5 text-xs">
              <Building2 className="h-3.5 w-3.5 text-indigo-400" />
              <span className="text-slate-300">
                Client: <strong className="text-white">{selectedClient.name}</strong>
              </span>
              <button
                type="button"
                onClick={() => onSelectClient("")}
                className="ml-1 text-indigo-400 hover:text-indigo-300 font-medium underline"
              >
                View all clients
              </button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <span className="text-xs font-medium text-slate-400">Client:</span>
              <select
                value=""
                onChange={(e) => onSelectClient(e.target.value)}
                className="rounded-xl bg-slate-950 border border-slate-800 px-3 py-1.5 text-xs text-white"
              >
                <option value="">All Visible Clients ({clients.length})</option>
                {clients.map((c) => (
                  <option key={c.id} value={c.id}>{c.name}</option>
                ))}
              </select>
            </div>
          )}
          <div className="flex items-center gap-2">
            <span className="text-xs font-medium text-slate-400">Status:</span>
            <select
              value={selectedStatus}
              onChange={(e) => setSelectedStatus(e.target.value)}
              className="rounded-xl bg-slate-950 border border-slate-800 px-3 py-1.5 text-xs text-white"
            >
              <option value="ALL">All Statuses</option>
              {CONTRACT_STATUSES.map((st) => (
                <option key={st.key} value={st.key}>{t.contractStatus(st.key)}</option>
              ))}
            </select>
          </div>
        </div>
        <div className="text-xs text-slate-400">
          Showing <strong className="text-white">{visibleRows.length}</strong> of {contracts.length} contract plan(s)
        </div>
      </div>

      {/* Contracts & Plans Data Table */}
      <div className="rounded-2xl bg-slate-900/70 border border-slate-800 overflow-hidden">
        {loading ? (
          <div className="p-8 text-sm text-slate-400">Loading contracts & plans...</div>
        ) : visibleRows.length === 0 ? (
          <div className="p-12 text-center text-sm text-slate-400">
            No contract plans match the current filter.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-slate-800 bg-slate-950/60 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                  <th className="py-3.5 px-4">Client</th>
                  <th className="py-3.5 px-4">Plan & Tier</th>
                  <th className="py-3.5 px-4">Status</th>
                  <th className="py-3.5 px-4">Start Time</th>
                  <th className="py-3.5 px-4">End Time</th>
                  <th className="py-3.5 px-4">Value & Quotas</th>
                  <th className="py-3.5 px-4 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/80 text-xs">
                {visibleRows.map((ctr) => {
                  const stMeta = CONTRACT_STATUSES.find((s) => s.key === ctr.status) || CONTRACT_STATUSES[0];
                  const windowBadge = computeTimeWindowBadge(ctr.startDate, ctr.endDate);
                  const resolvedClientName = ctr.clientName || clientMap[ctr.clientId] || ctr.clientId;

                  return (
                    <tr key={ctr.id} className="hover:bg-slate-900/90 transition align-top">
                      <td className="py-4 px-4">
                        <button
                          onClick={() => {
                            onSelectClient(ctr.clientId);
                            onNavigate("/procurements");
                          }}
                          className="font-semibold text-white hover:text-indigo-300 text-left"
                        >
                          {resolvedClientName}
                        </button>
                      </td>

                      <td className="py-4 px-4 space-y-1">
                        <div className="font-semibold text-slate-100 flex items-center gap-2">
                          <FileCheck2 className="h-3.5 w-3.5 text-emerald-400 shrink-0" />
                          <span>{ctr.planName}</span>
                        </div>
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="rounded bg-indigo-500/15 border border-indigo-500/30 px-2 py-0.5 text-[11px] font-medium text-indigo-300">
                            {t.contractTier(ctr.tier)}
                          </span>
                          <span className="text-[11px] text-slate-400">
                            {ctr.includesProcurementAssistance ? "• Full Procurement Assistance" : "• Evaluation Only"}
                          </span>
                        </div>
                        {ctr.scopeNotes && (
                          <div className="text-[11px] text-slate-500 max-w-xs line-clamp-1">{ctr.scopeNotes}</div>
                        )}
                      </td>

                      <td className="py-4 px-4">
                        {can("eval:contract:manage") ? (
                          <select
                            value={ctr.status}
                            onChange={(e) => handleQuickStatusChange(ctr.id, e.target.value as ContractStatus)}
                            className={`rounded-lg border px-2.5 py-1 text-xs font-semibold ${stMeta.badgeClass}`}
                          >
                            {CONTRACT_STATUSES.map((s) => (
                              <option key={s.key} value={s.key} className="bg-slate-900 text-white">
                                {t.contractStatus(s.key)}
                              </option>
                            ))}
                          </select>
                        ) : (
                          <span className={`inline-block rounded-lg border px-2.5 py-1 text-xs font-semibold ${stMeta.badgeClass}`}>
                            {t.contractStatus(stMeta.key)}
                          </span>
                        )}
                      </td>

                      <td className="py-4 px-4 whitespace-nowrap text-slate-300">
                        <div className="inline-flex items-center gap-1.5">
                          <CalendarClock className="h-3.5 w-3.5 text-slate-500" />
                          {formatDateTimeDisplay(ctr.startDate)}
                        </div>
                      </td>

                      <td className="py-4 px-4 whitespace-nowrap space-y-1">
                        <div className="text-slate-300">{formatDateTimeDisplay(ctr.endDate)}</div>
                        {windowBadge && (
                          <span className={`inline-block rounded-md border px-2 py-0.5 text-[10px] font-medium ${windowBadge.tone}`}>
                            {windowBadge.text}
                          </span>
                        )}
                      </td>

                      <td className="py-4 px-4 whitespace-nowrap space-y-0.5">
                        <div className="font-semibold text-white">${ctr.annualValueUsd.toLocaleString()}/yr</div>
                        <div className="text-[11px] text-slate-400">
                          {ctr.maxProcurements} procurements • {ctr.maxEvaluationsPerProcurement} evals/proc
                        </div>
                      </td>

                      <td className="py-4 px-4 whitespace-nowrap text-right">
                        {can("eval:contract:manage") && (
                          <div className="inline-flex items-center gap-2">
                            <button
                              onClick={() => setEditing(ctr)}
                              className="inline-flex items-center gap-1 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-700 px-2.5 py-1.5 text-xs text-slate-200"
                            >
                              <Pencil className="h-3 w-3" /> Edit
                            </button>
                            <button
                              onClick={() => handleDelete(ctr.id)}
                              title="Delete contract"
                              className="rounded-lg bg-slate-800/80 hover:bg-rose-950 border border-slate-700 hover:border-rose-800 p-1.5 text-rose-400"
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </button>
                          </div>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Create / Edit Contract Plan Modal */}
      {editing && (
        <div className="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4">
          <form onSubmit={handleSave} className="w-full max-w-xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[92vh] overflow-y-auto">
            <div className="flex items-center justify-between">
              <h3 className="text-lg font-semibold text-white">
                {editing.id ? "Edit Contract & Plan" : "New Client Contract & Plan"}
              </h3>
              <button type="button" onClick={() => setEditing(null)} className="text-slate-400 hover:text-white">
                <X className="h-5 w-5" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Client *</label>
                <select
                  required
                  value={editing.clientId || ""}
                  onChange={(e) => setEditing({ ...editing, clientId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  <option value="">Select client...</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>{c.name}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Contract Status *</label>
                <select
                  value={editing.status || "ACTIVE"}
                  onChange={(e) => setEditing({ ...editing, status: e.target.value as ContractStatus })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  {CONTRACT_STATUSES.map((st) => (
                    <option key={st.key} value={st.key}>{t.contractStatus(st.key)}</option>
                  ))}
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Plan / Contract Name *</label>
              <input
                required
                value={editing.planName || ""}
                onChange={(e) => setEditing({ ...editing, planName: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Start Date & Time *</label>
                <input
                  required
                  type="datetime-local"
                  value={toDateTimeLocalValue(editing.startDate)}
                  onChange={(e) => setEditing({ ...editing, startDate: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">End Date & Time *</label>
                <input
                  required
                  type="datetime-local"
                  value={toDateTimeLocalValue(editing.endDate)}
                  onChange={(e) => setEditing({ ...editing, endDate: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Plan Tier</label>
                <select
                  value={editing.tier || "ENTERPRISE_EXECUTION"}
                  onChange={(e) => setEditing({ ...editing, tier: e.target.value as any })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  <option value="ADVISORY">{t.contractTier("ADVISORY")}</option>
                  <option value="GROWTH">{t.contractTier("GROWTH")}</option>
                  <option value="ENTERPRISE_EXECUTION">{t.contractTier("ENTERPRISE_EXECUTION")}</option>
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Annual Value (USD)</label>
                <input
                  type="number"
                  value={editing.annualValueUsd ?? 0}
                  onChange={(e) => setEditing({ ...editing, annualValueUsd: Number(e.target.value) })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Max Procurements</label>
                <input
                  type="number"
                  value={editing.maxProcurements ?? 10}
                  onChange={(e) => setEditing({ ...editing, maxProcurements: Number(e.target.value) })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Max Company Evaluations / Procurement</label>
                <input
                  type="number"
                  value={editing.maxEvaluationsPerProcurement ?? 20}
                  onChange={(e) => setEditing({ ...editing, maxEvaluationsPerProcurement: Number(e.target.value) })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <label className="flex items-center gap-2.5 text-xs text-slate-200 cursor-pointer pt-5">
                <input
                  type="checkbox"
                  checked={editing.includesProcurementAssistance ?? true}
                  onChange={(e) => setEditing({ ...editing, includesProcurementAssistance: e.target.checked })}
                />
                Includes post-evaluation procurement execution assistance
              </label>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Scope Notes</label>
              <textarea
                rows={2}
                value={editing.scopeNotes || ""}
                onChange={(e) => setEditing({ ...editing, scopeNotes: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button type="button" onClick={() => setEditing(null)} className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300">
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white">
                Save Contract Plan
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
