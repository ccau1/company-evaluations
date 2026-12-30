import React, { useEffect, useState } from "react";
import {
  ArrowRight,
  Briefcase,
  Building2,
  ExternalLink,
  FileCheck2,
  Globe,
  Layers,
  Lock,
  Mail,
  Pencil,
  Plus,
  ShieldAlert,
  Trash2,
  UserCheck,
  Users,
  X,
} from "lucide-react";
import { apiRequest } from "../api/client";
import { useI18n } from "../i18n";
import {
  CORE_RULE_DOMAINS,
  type AuditConcern,
  type Client,
  type ClientRule,
  type ContractPlan,
  type OrgMember,
  type Procurement,
  type Team,
} from "../types";

interface Props {
  orgId: string;
  selectedClientId: string;
  onSelectClient: (clientId: string) => void;
  onClientsChanged: () => void;
  can: (action: string) => boolean;
  scopedToClient: boolean;
  onNavigate: (path: string) => void;
}

export function ClientsPage({
  orgId,
  selectedClientId,
  onSelectClient,
  onClientsChanged,
  can,
  scopedToClient,
  onNavigate,
}: Props) {
  const t = useI18n();
  const [clients, setClients] = useState<Client[]>([]);
  const [contracts, setContracts] = useState<ContractPlan[]>([]);
  const [procurements, setProcurements] = useState<Procurement[]>([]);
  const [members, setMembers] = useState<OrgMember[]>([]);
  const [teams, setTeams] = useState<Team[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [editingClient, setEditingClient] = useState<Partial<Client> | null>(null);

  async function loadAll() {
    setLoading(true);
    try {
      const [cRes, ctrRes, pRes, mRes, tRes] = await Promise.all([
        apiRequest<Client[]>(`/api/orgs/${orgId}/clients`, {}, orgId),
        apiRequest<ContractPlan[]>(`/api/orgs/${orgId}/contracts`, {}, orgId).catch(() => []),
        apiRequest<Procurement[]>(`/api/orgs/${orgId}/procurements`, {}, orgId).catch(() => []),
        apiRequest<OrgMember[]>(`/api/orgs/${orgId}/members`, {}, orgId).catch(() => []),
        apiRequest<Team[]>(`/api/orgs/${orgId}/teams`, {}, orgId).catch(() => []),
      ]);
      setClients(cRes || []);
      setContracts(ctrRes || []);
      setProcurements(pRes || []);
      setMembers(mRes || []);
      setTeams(tRes || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadAll();
  }, [orgId]);

  async function saveClient(e: React.FormEvent) {
    e.preventDefault();
    if (!editingClient) return;
    setError("");
    try {
      const isEdit = Boolean(editingClient.id);
      const saved = await apiRequest<Client>(
        isEdit ? `/api/orgs/${orgId}/clients/${editingClient.id}` : `/api/orgs/${orgId}/clients`,
        {
          method: isEdit ? "PUT" : "POST",
          body: JSON.stringify(editingClient),
        },
        orgId
      );
      setEditingClient(null);
      await loadAll();
      onClientsChanged();
      if (!isEdit && saved?.id && selectedClientId) {
        onSelectClient(saved.id);
      }
    } catch (err: any) {
      setError(err.message);
    }
  }

  function toggleId(list: string[] | undefined, id: string): string[] {
    const cur = list || [];
    return cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id];
  }

  const focusedClient = selectedClientId ? clients.find((c) => c.id === selectedClientId) || null : null;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-bold text-white tracking-tight">
              {focusedClient ? focusedClient.name : "Clients Directory"}
            </h1>
            {focusedClient && (
              <span className="rounded-full bg-indigo-500/15 border border-indigo-500/30 px-3 py-0.5 text-xs font-semibold text-indigo-300">
                Client Profile
              </span>
            )}
          </div>
          <p className="text-sm text-slate-400 mt-0.5">
            {focusedClient ? (
              <>
                Dedicated profile, RBAC visibility assignments, and engagement summary for{" "}
                <strong className="text-slate-200">{focusedClient.name}</strong>.
              </>
            ) : (
              <>
                Manage client profiles and user/team RBAC visibility scopes. Select any client in the sidebar to focus all tabs on a single client.
              </>
            )}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          {scopedToClient && (
            <span className="inline-flex items-center gap-1.5 rounded-xl bg-amber-950/70 border border-amber-700/50 px-3 py-1.5 text-xs text-amber-300">
              <Lock className="h-3.5 w-3.5" /> Scoped to your user & team assignments
            </span>
          )}
          {focusedClient && (
            <button
              type="button"
              onClick={() => onSelectClient("")}
              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 text-xs font-medium text-slate-200 transition"
            >
              <Layers className="h-3.5 w-3.5 text-indigo-300" /> View all clients
            </button>
          )}
          {focusedClient && can("eval:client:update") && (
            <button
              type="button"
              onClick={() => setEditingClient(focusedClient)}
              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 text-xs font-semibold text-white transition"
            >
              <Pencil className="h-3.5 w-3.5 text-indigo-300" /> Edit & Access
            </button>
          )}
          {can("eval:client:create") && (
            <button
              onClick={() =>
                setEditingClient({
                  name: "",
                  industry: "",
                  website: "",
                  primaryContactName: "",
                  primaryContactEmail: "",
                  notes: "",
                  assignedUserIds: [],
                  assignedTeamIds: [],
                })
              }
              className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> Onboard Client
            </button>
          )}
        </div>
      </div>

      {error && (
        <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">{error}</div>
      )}

      {loading ? (
        <div className="text-sm text-slate-400">Loading client data...</div>
      ) : focusedClient ? (
        /* SINGLE CLIENT FOCUSED VIEW ("Client" Tab) */
        (() => {
          const cliContracts = contracts.filter((c) => c.clientId === focusedClient.id);
          const activeContracts = cliContracts.filter((c) => c.status === "ACTIVE");
          const cliProcs = procurements.filter((p) => p.clientId === focusedClient.id);
          const assignedTeams = teams.filter((tm) => focusedClient.assignedTeamIds?.includes(tm.id));
          const assignedUsers = members.filter((m) => focusedClient.assignedUserIds?.includes(m.userId));

          return (
            <div className="space-y-6">
              <div className="grid grid-cols-1 lg:grid-cols-3 gap-5">
                {/* Primary Profile Card */}
                <div className="lg:col-span-2 rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-5">
                  <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex items-start gap-3.5">
                      <div className="h-12 w-12 rounded-xl bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-300 shrink-0">
                        <Building2 className="h-6 w-6" />
                      </div>
                      <div>
                        <h2 className="text-lg font-semibold text-white">{focusedClient.name}</h2>
                        <div className="text-xs text-slate-400 mt-0.5">
                          {focusedClient.industry || "Commercial Enterprise"}
                        </div>
                      </div>
                    </div>
                    <span
                      className={`shrink-0 rounded-full border px-3 py-1 text-xs font-semibold ${
                        activeContracts.length > 0
                          ? "bg-emerald-950/80 border-emerald-700/50 text-emerald-300"
                          : "bg-slate-800/80 border-slate-700 text-slate-400"
                      }`}
                    >
                      {activeContracts.length > 0
                        ? `${activeContracts.length} Active Contract Plan${activeContracts.length > 1 ? "s" : ""}`
                        : "No Active Contract Plan"}
                    </span>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                    <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3.5 space-y-1">
                      <div className="text-[11px] text-slate-500 flex items-center gap-1.5">
                        <UserCheck className="h-3.5 w-3.5 text-indigo-400" /> Primary Contact
                      </div>
                      <div className="text-xs font-semibold text-white">
                        {focusedClient.primaryContactName || "Not specified"}
                      </div>
                    </div>
                    <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3.5 space-y-1">
                      <div className="text-[11px] text-slate-500 flex items-center gap-1.5">
                        <Mail className="h-3.5 w-3.5 text-indigo-400" /> Contact Email
                      </div>
                      <div className="text-xs font-semibold text-white truncate">
                        {focusedClient.primaryContactEmail || "Not specified"}
                      </div>
                    </div>
                    <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3.5 space-y-1">
                      <div className="text-[11px] text-slate-500 flex items-center gap-1.5">
                        <Globe className="h-3.5 w-3.5 text-indigo-400" /> Website
                      </div>
                      {focusedClient.website ? (
                        <a
                          href={focusedClient.website}
                          target="_blank"
                          rel="noreferrer"
                          className="text-xs font-semibold text-indigo-300 hover:text-indigo-200 inline-flex items-center gap-1 truncate"
                        >
                          {focusedClient.website.replace(/^https?:\/\//, "")}
                          <ExternalLink className="h-3 w-3 shrink-0" />
                        </a>
                      ) : (
                        <div className="text-xs font-semibold text-slate-400">Not specified</div>
                      )}
                    </div>
                  </div>

                  <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-4 space-y-1.5">
                    <div className="text-xs font-semibold text-slate-300">Strategic Mandate & Notes</div>
                    <p className="text-xs text-slate-400 leading-relaxed">
                      {focusedClient.notes || "No strategic notes recorded for this client yet."}
                    </p>
                  </div>

                  {/* Layer 3 Standing Client Rules & Audit Concerns */}
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                    <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3.5 space-y-2">
                      <div className="text-xs font-semibold text-indigo-300">
                        Standing Client Rules ({focusedClient.rules?.length || 0})
                      </div>
                      {(focusedClient.rules || []).length === 0 ? (
                        <div className="text-[11px] text-slate-500">No standing rules configured.</div>
                      ) : (
                        (focusedClient.rules || []).map((cr, idx) => (
                          <div key={idx} className="text-[11px] text-slate-300">
                            <strong className="text-white">{cr.title}:</strong>{" "}
                            <span className="text-slate-400">{cr.instruction}</span>
                          </div>
                        ))
                      )}
                    </div>
                    <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3.5 space-y-2">
                      <div className="text-xs font-semibold text-amber-300 flex items-center gap-1.5">
                        <ShieldAlert className="h-3.5 w-3.5" /> Standing Audit Concerns ({focusedClient.auditConcerns?.length || 0})
                      </div>
                      {(focusedClient.auditConcerns || []).length === 0 ? (
                        <div className="text-[11px] text-slate-500">No standing audit concerns configured.</div>
                      ) : (
                        (focusedClient.auditConcerns || []).map((ac, idx) => (
                          <div key={idx} className="text-[11px] text-slate-300">
                            <strong className="text-white">{ac.title}:</strong>{" "}
                            <span className="text-slate-400">{ac.concern}</span>
                          </div>
                        ))
                      )}
                    </div>
                  </div>
                </div>

                {/* Access Scope & Quick Navigation Card */}
                <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 flex flex-col justify-between space-y-5">
                  <div className="space-y-4">
                    <div>
                      <h3 className="text-sm font-semibold text-white flex items-center gap-2">
                        <Users className="h-4 w-4 text-indigo-400" /> RBAC Visibility & Access
                      </h3>
                      <p className="text-xs text-slate-400 mt-1">
                        Teams and Client Managers permitted to view this client&apos;s contracts and procurements.
                      </p>
                    </div>

                    <div className="space-y-2.5">
                      <div>
                        <div className="text-[11px] font-medium text-slate-500 mb-1.5">Assigned Teams</div>
                        <div className="flex flex-wrap gap-1.5">
                          {assignedTeams.length > 0 ? (
                            assignedTeams.map((tm) => (
                              <span
                                key={tm.id}
                                className="text-xs rounded-lg bg-indigo-950/90 border border-indigo-800/60 px-2.5 py-1 text-indigo-300"
                              >
                                {tm.name}
                              </span>
                            ))
                          ) : (
                            <span className="text-xs text-slate-500">None assigned</span>
                          )}
                        </div>
                      </div>

                      <div>
                        <div className="text-[11px] font-medium text-slate-500 mb-1.5">Assigned Client Managers</div>
                        <div className="flex flex-wrap gap-1.5">
                          {assignedUsers.length > 0 ? (
                            assignedUsers.map((u) => (
                              <span
                                key={u.userId}
                                className="text-xs rounded-lg bg-slate-800 border border-slate-700 px-2.5 py-1 text-slate-300"
                              >
                                {u.userName}
                              </span>
                            ))
                          ) : (
                            <span className="text-xs text-slate-500">Org Admins & Analysts only</span>
                          )}
                        </div>
                      </div>
                    </div>
                  </div>

                  <div className="pt-4 border-t border-slate-800 space-y-2">
                    <button
                      onClick={() => onNavigate("/contracts")}
                      className="w-full flex items-center justify-between rounded-xl bg-emerald-600/15 hover:bg-emerald-600/25 border border-emerald-500/30 px-3.5 py-2.5 text-xs font-semibold text-emerald-300 transition"
                    >
                      <span className="inline-flex items-center gap-2">
                        <FileCheck2 className="h-4 w-4" /> Contracts & Plans ({cliContracts.length})
                      </span>
                      <ArrowRight className="h-3.5 w-3.5" />
                    </button>
                    <button
                      onClick={() => onNavigate("/procurements")}
                      className="w-full flex items-center justify-between rounded-xl bg-indigo-600/15 hover:bg-indigo-600/25 border border-indigo-500/30 px-3.5 py-2.5 text-xs font-semibold text-indigo-300 transition"
                    >
                      <span className="inline-flex items-center gap-2">
                        <Briefcase className="h-4 w-4" /> Procurements ({cliProcs.length})
                      </span>
                      <ArrowRight className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          );
        })()
      ) : (
        /* ALL CLIENTS DIRECTORY VIEW ("Clients" Tab) */
        <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
          {clients.map((cli) => {
            const cliContracts = contracts.filter((c) => c.clientId === cli.id);
            const activeCount = cliContracts.filter((c) => c.status === "ACTIVE").length;
            const assignedTeams = teams.filter((tm) => cli.assignedTeamIds?.includes(tm.id));
            const assignedUsers = members.filter((m) => cli.assignedUserIds?.includes(m.userId));

            return (
              <div key={cli.id} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 flex flex-col justify-between space-y-5">
                <div className="space-y-4">
                  <div className="flex items-start justify-between gap-3">
                    <div className="flex items-start gap-3.5 min-w-0">
                      <div className="h-11 w-11 rounded-xl bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-300 shrink-0">
                        <Building2 className="h-5 w-5" />
                      </div>
                      <div className="min-w-0">
                        <button
                          type="button"
                          onClick={() => onSelectClient(cli.id)}
                          className="text-left text-lg font-semibold text-white hover:text-indigo-300 leading-snug transition"
                        >
                          {cli.name}
                        </button>
                        <div className="text-xs text-slate-400 mt-0.5">
                          {cli.industry || "Commercial"}
                          {cli.primaryContactName ? ` • ${cli.primaryContactName}` : ""}
                        </div>
                      </div>
                    </div>

                    <span
                      className={`shrink-0 rounded-full border px-2.5 py-0.5 text-[11px] font-medium ${
                        activeCount > 0
                          ? "bg-emerald-950/80 border-emerald-700/50 text-emerald-300"
                          : "bg-slate-800/80 border-slate-700 text-slate-400"
                      }`}
                    >
                      {activeCount > 0 ? `${activeCount} Active Plan${activeCount > 1 ? "s" : ""}` : "No Active Plan"}
                    </span>
                  </div>

                  {cli.notes && <p className="text-xs text-slate-400 leading-relaxed">{cli.notes}</p>}

                  {/* Assigned Teams & Client Managers */}
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span className="text-[11px] text-slate-500 flex items-center gap-1 mr-1">
                      <Users className="h-3 w-3" /> Assigned Access:
                    </span>
                    {assignedTeams.map((tm) => (
                      <span key={tm.id} className="text-[11px] rounded-md bg-indigo-950/90 border border-indigo-800/60 px-2 py-0.5 text-indigo-300">
                        Team: {tm.name}
                      </span>
                    ))}
                    {assignedUsers.map((u) => (
                      <span key={u.userId} className="text-[11px] rounded-md bg-slate-800 border border-slate-700 px-2 py-0.5 text-slate-300">
                        {u.userName}
                      </span>
                    ))}
                    {assignedTeams.length === 0 && assignedUsers.length === 0 && (
                      <span className="text-[11px] text-slate-500">Org Admins / Analysts only</span>
                    )}
                  </div>
                </div>

                {/* Client Actions Row */}
                <div className="flex flex-wrap items-center gap-2.5 pt-4 border-t border-slate-800/80">
                  <button
                    onClick={() => {
                      onSelectClient(cli.id);
                      onNavigate("/procurements");
                    }}
                    className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600/15 hover:bg-indigo-600/25 border border-indigo-500/30 px-3.5 py-2 text-xs font-semibold text-indigo-300 whitespace-nowrap transition"
                  >
                    Procurements <ArrowRight className="h-3.5 w-3.5" />
                  </button>
                  <button
                    onClick={() => {
                      onSelectClient(cli.id);
                      onNavigate("/contracts");
                    }}
                    className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600/15 hover:bg-emerald-600/25 border border-emerald-500/30 px-3.5 py-2 text-xs font-semibold text-emerald-300 whitespace-nowrap transition"
                  >
                    <FileCheck2 className="h-3.5 w-3.5" /> Contracts & Plans ({cliContracts.length})
                  </button>
                  {can("eval:client:update") && (
                    <button
                      onClick={() => setEditingClient(cli)}
                      className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800/90 hover:bg-slate-700 border border-slate-700/80 px-3.5 py-2 text-xs font-medium text-slate-200 whitespace-nowrap transition"
                    >
                      <Pencil className="h-3.5 w-3.5 text-slate-400" /> Edit & Access
                    </button>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Client Modal */}
      {editingClient && (
        <div className="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4">
          <form onSubmit={saveClient} className="w-full max-w-xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[90vh] overflow-y-auto">
            <div className="flex items-center justify-between">
              <h3 className="text-lg font-semibold text-white">
                {editingClient.id ? "Edit Client & Access Scope" : "Onboard New Client"}
              </h3>
              <button type="button" onClick={() => setEditingClient(null)} className="text-slate-400 hover:text-white">
                <X className="h-5 w-5" />
              </button>
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Client Name *</label>
                <input
                  required
                  value={editingClient.name || ""}
                  onChange={(e) => setEditingClient({ ...editingClient, name: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Industry</label>
                <input
                  value={editingClient.industry || ""}
                  onChange={(e) => setEditingClient({ ...editingClient, industry: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Primary Contact Name</label>
                <input
                  value={editingClient.primaryContactName || ""}
                  onChange={(e) => setEditingClient({ ...editingClient, primaryContactName: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Primary Contact Email</label>
                <input
                  value={editingClient.primaryContactEmail || ""}
                  onChange={(e) => setEditingClient({ ...editingClient, primaryContactEmail: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Website</label>
              <input
                value={editingClient.website || ""}
                onChange={(e) => setEditingClient({ ...editingClient, website: e.target.value })}
                placeholder="https://example.com"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Strategic Notes</label>
              <textarea
                rows={2}
                value={editingClient.notes || ""}
                onChange={(e) => setEditingClient({ ...editingClient, notes: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            {/* Layer 3: Scoped Standing Client Evaluation Rules (No conditions needed — scoped to this client) */}
            <div className="pt-2 border-t border-slate-800 space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-indigo-300">
                  Layer 3 — Standing Client Evaluation Rules (Researchers)
                </span>
                <button
                  type="button"
                  onClick={() => {
                    const next: ClientRule = {
                      dimension: "compliance_security",
                      severity: "MUST_HAVE",
                      title: "",
                      instruction: "",
                    };
                    setEditingClient({ ...editingClient, rules: [...(editingClient.rules || []), next] });
                  }}
                  className="text-xs text-indigo-400 hover:text-indigo-300 font-medium"
                >
                  + Add Client Rule
                </button>
              </div>
              {(editingClient.rules || []).map((cr, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950 border border-slate-800 p-3 space-y-2">
                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <input
                      required
                      placeholder="Rule title"
                      value={cr.title}
                      onChange={(e) => {
                        const next = [...(editingClient.rules || [])];
                        next[idx] = { ...cr, title: e.target.value };
                        setEditingClient({ ...editingClient, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={cr.dimension}
                      onChange={(e) => {
                        const next = [...(editingClient.rules || [])];
                        next[idx] = { ...cr, dimension: e.target.value };
                        setEditingClient({ ...editingClient, rules: next });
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
                        value={cr.severity || "MUST_HAVE"}
                        onChange={(e) => {
                          const next = [...(editingClient.rules || [])];
                          next[idx] = { ...cr, severity: e.target.value };
                          setEditingClient({ ...editingClient, rules: next });
                        }}
                        className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                      >
                        <option value="DEALBREAKER">Dealbreaker</option>
                        <option value="MUST_HAVE">Must-Have</option>
                        <option value="SCORED">Scored</option>
                        <option value="ADVISORY">Advisory</option>
                      </select>
                      <button
                        type="button"
                        onClick={() =>
                          setEditingClient({
                            ...editingClient,
                            rules: (editingClient.rules || []).filter((_, i) => i !== idx),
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
                    placeholder="Standing rule instruction inherited by all procurements for this client..."
                    value={cr.instruction}
                    onChange={(e) => {
                      const next = [...(editingClient.rules || [])];
                      next[idx] = { ...cr, instruction: e.target.value };
                      setEditingClient({ ...editingClient, rules: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>

            {/* Layer 3: Scoped Standing Client Audit Concerns (For Red-Team Auditor) */}
            <div className="pt-2 border-t border-slate-800 space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-amber-300">
                  Layer 3 — Standing Client Audit Concerns (Red-Team Auditor)
                </span>
                <button
                  type="button"
                  onClick={() => {
                    const next: AuditConcern = {
                      title: "",
                      concern: "",
                      severity: "HIGH",
                      enabled: true,
                    };
                    setEditingClient({
                      ...editingClient,
                      auditConcerns: [...(editingClient.auditConcerns || []), next],
                    });
                  }}
                  className="text-xs text-amber-400 hover:text-amber-300 font-medium"
                >
                  + Add Audit Concern
                </button>
              </div>
              {(editingClient.auditConcerns || []).map((ac, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950 border border-slate-800 p-3 space-y-2">
                  <div className="flex items-center gap-2">
                    <input
                      required
                      placeholder="Concern title"
                      value={ac.title}
                      onChange={(e) => {
                        const next = [...(editingClient.auditConcerns || [])];
                        next[idx] = { ...ac, title: e.target.value };
                        setEditingClient({ ...editingClient, auditConcerns: next });
                      }}
                      className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={ac.severity || "HIGH"}
                      onChange={(e) => {
                        const next = [...(editingClient.auditConcerns || [])];
                        next[idx] = { ...ac, severity: e.target.value };
                        setEditingClient({ ...editingClient, auditConcerns: next });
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
                        setEditingClient({
                          ...editingClient,
                          auditConcerns: (editingClient.auditConcerns || []).filter((_, i) => i !== idx),
                        })
                      }
                      className="text-rose-400"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <input
                    required
                    placeholder="Standing worry or lock-in risk the Auditor must challenge for this client..."
                    value={ac.concern}
                    onChange={(e) => {
                      const next = [...(editingClient.auditConcerns || [])];
                      next[idx] = { ...ac, concern: e.target.value };
                      setEditingClient({ ...editingClient, auditConcerns: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>

            {/* Team & User Assignment for CLIENT_MANAGER RBAC scoping */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-800">
              <div>
                <div className="text-xs font-semibold text-slate-300 mb-2">Assigned Teams (RBAC Scope)</div>
                <div className="space-y-1.5 max-h-36 overflow-y-auto">
                  {teams.map((tm) => (
                    <label key={tm.id} className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                      <input
                        type="checkbox"
                        checked={editingClient.assignedTeamIds?.includes(tm.id) || false}
                        onChange={() =>
                          setEditingClient({
                            ...editingClient,
                            assignedTeamIds: toggleId(editingClient.assignedTeamIds, tm.id),
                          })
                        }
                      />
                      {tm.name}
                    </label>
                  ))}
                </div>
              </div>
              <div>
                <div className="text-xs font-semibold text-slate-300 mb-2">Assigned Client Managers</div>
                <div className="space-y-1.5 max-h-36 overflow-y-auto">
                  {members.map((m) => (
                    <label key={m.userId} className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                      <input
                        type="checkbox"
                        checked={editingClient.assignedUserIds?.includes(m.userId) || false}
                        onChange={() =>
                          setEditingClient({
                            ...editingClient,
                            assignedUserIds: toggleId(editingClient.assignedUserIds, m.userId),
                          })
                        }
                      />
                      {m.userName} ({t.role(m.role)})
                    </label>
                  ))}
                </div>
              </div>
            </div>

            <div className="flex justify-end gap-2 pt-3">
              <button type="button" onClick={() => setEditingClient(null)} className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300">
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white">
                Save Client
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
