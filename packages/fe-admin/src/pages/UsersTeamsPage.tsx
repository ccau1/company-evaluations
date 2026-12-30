import React, { useEffect, useState } from "react";
import { CheckCircle2, Copy, MailPlus, Plus, ShieldAlert, Trash2, Users, X } from "lucide-react";
import { apiRequest } from "../api/client";
import { useI18n } from "../i18n";
import type { OrgInvitation, OrgMember, OrgRole, Team } from "../types";

interface Props {
  orgId: string;
  can: (action: string) => boolean;
}

export function UsersTeamsPage({ orgId, can }: Props) {
  const t = useI18n();
  const [members, setMembers] = useState<OrgMember[]>([]);
  const [invitations, setInvitations] = useState<OrgInvitation[]>([]);
  const [teams, setTeams] = useState<Team[]>([]);
  const [rbac, setRbac] = useState<{
    catalog: { action: string; description: string; category: string }[];
    overrides: { id: string; userId: string; action: string; effect: "Allow" | "Deny" }[];
  }>({ catalog: [], overrides: [] });

  const [inviteForm, setInviteForm] = useState({ email: "", role: "CLIENT_MANAGER" as OrgRole, teamId: "" });
  const [editingTeam, setEditingTeam] = useState<Partial<Team> | null>(null);
  const [overrideForm, setOverrideForm] = useState({
    userId: "",
    action: "eval:client:delete",
    effect: "Deny" as "Allow" | "Deny",
  });
  const [copiedInviteId, setCopiedInviteId] = useState("");
  const [error, setError] = useState("");

  async function load() {
    setError("");
    try {
      const [m, inv, tm, rb] = await Promise.all([
        apiRequest<OrgMember[]>(`/api/orgs/${orgId}/members`, {}, orgId),
        apiRequest<OrgInvitation[]>(`/api/orgs/${orgId}/invitations`, {}, orgId),
        apiRequest<Team[]>(`/api/orgs/${orgId}/teams`, {}, orgId),
        apiRequest<any>(`/api/orgs/${orgId}/rbac`, {}, orgId),
      ]);
      setMembers(m || []);
      setInvitations(inv || []);
      setTeams(tm || []);
      setRbac({
        catalog: rb?.catalog || [],
        overrides: rb?.overrides || [],
      });
      if (!overrideForm.userId && m?.length > 0) {
        setOverrideForm((prev) => ({ ...prev, userId: m[0].userId }));
      }
    } catch (err: any) {
      setError(err.message || "Failed to load users and teams");
    }
  }

  useEffect(() => {
    load();
  }, [orgId]);

  async function sendInvite(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      await apiRequest(`/api/orgs/${orgId}/invitations`, { method: "POST", body: JSON.stringify(inviteForm) }, orgId);
      setInviteForm({ ...inviteForm, email: "" });
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function changeMemberRole(userId: string, role: OrgRole) {
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/members/${userId}`,
        { method: "PATCH", body: JSON.stringify({ role }) },
        orgId
      );
      await load();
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
        isEdit ? `/api/orgs/${orgId}/teams/${editingTeam.id}` : `/api/orgs/${orgId}/teams`,
        { method: isEdit ? "PUT" : "POST", body: JSON.stringify(editingTeam) },
        orgId
      );
      setEditingTeam(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function addOverride(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/rbac/overrides`,
        { method: "POST", body: JSON.stringify(overrideForm) },
        orgId
      );
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function removeOverride(id: string) {
    setError("");
    try {
      await apiRequest(`/api/orgs/${orgId}/rbac/overrides/${id}`, { method: "DELETE" }, orgId);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-white tracking-tight">Users &amp; Teams</h1>
        <p className="text-sm text-slate-400 mt-0.5">
          Manage organization members, invitations, advisory deal-desk teams for client scoping, and per-user RBAC permission overrides.
        </p>
      </div>

      {error && (
        <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">
          {error}
        </div>
      )}

      {/* Members & Invitations */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-base font-semibold text-white">Organization Members ({members.length})</h2>
          </div>
          <div className="space-y-2.5">
            {members.map((m) => {
              const memberTeams = teams.filter((tm) => tm.memberIds?.includes(m.userId));
              return (
                <div
                  key={m.userId}
                  className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5 flex flex-wrap items-center justify-between gap-3"
                >
                  <div className="min-w-0">
                    <div className="text-xs font-semibold text-white truncate">{m.userName}</div>
                    <div className="text-[11px] text-slate-400 truncate">{m.userEmail}</div>
                    {memberTeams.length > 0 && (
                      <div className="flex flex-wrap gap-1 mt-1.5">
                        {memberTeams.map((tm) => (
                          <span
                            key={tm.id}
                            className="rounded bg-indigo-950/80 border border-indigo-800/60 px-1.5 py-0.5 text-[10px] text-indigo-300"
                          >
                            {tm.name}
                          </span>
                        ))}
                      </div>
                    )}
                  </div>
                  <select
                    disabled={!can("eval:org:manage")}
                    value={m.role}
                    onChange={(e) => changeMemberRole(m.userId, e.target.value as OrgRole)}
                    className="shrink-0 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs font-medium text-indigo-300"
                  >
                    <option value="ORG_ADMIN">{t.role("ORG_ADMIN")}</option>
                    <option value="CLIENT_MANAGER">{t.role("CLIENT_MANAGER")}</option>
                    <option value="ANALYST">{t.role("ANALYST")}</option>
                    <option value="VIEWER">{t.role("VIEWER")}</option>
                  </select>
                </div>
              );
            })}
          </div>
        </div>

        <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
          <div className="space-y-1">
            <h2 className="text-base font-semibold text-white flex items-center gap-2">
              <MailPlus className="h-4 w-4 text-indigo-400" /> Invite Users
            </h2>
            <p className="text-xs text-slate-400">
              Generate invitation links for colleagues to join with password credentials or enterprise SSO.
            </p>
          </div>

          {can("eval:org:manage") && (
            <form onSubmit={sendInvite} className="space-y-2.5">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <input
                  required
                  type="email"
                  placeholder="colleague@firm.com"
                  value={inviteForm.email}
                  onChange={(e) => setInviteForm({ ...inviteForm, email: e.target.value })}
                  className="rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
                <select
                  value={inviteForm.role}
                  onChange={(e) => setInviteForm({ ...inviteForm, role: e.target.value as OrgRole })}
                  className="rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="CLIENT_MANAGER">{t.role("CLIENT_MANAGER")}</option>
                  <option value="ANALYST">{t.role("ANALYST")}</option>
                  <option value="VIEWER">{t.role("VIEWER")}</option>
                  <option value="ORG_ADMIN">{t.role("ORG_ADMIN")}</option>
                </select>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <select
                  value={inviteForm.teamId}
                  onChange={(e) => setInviteForm({ ...inviteForm, teamId: e.target.value })}
                  className="flex-1 min-w-[180px] rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="">Optional: Assign to team on join...</option>
                  {teams.map((tm) => (
                    <option key={tm.id} value={tm.id}>
                      {tm.name}
                    </option>
                  ))}
                </select>
                <button
                  type="submit"
                  className="shrink-0 whitespace-nowrap rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
                >
                  Generate Invite
                </button>
              </div>
            </form>
          )}

          <div className="space-y-2">
            {invitations.length === 0 ? (
              <div className="text-xs text-slate-500 py-2">No invitations issued yet.</div>
            ) : (
              invitations.map((inv) => {
                const fullLink = `${typeof window !== "undefined" ? window.location.origin : ""}/login?invite=${inv.token}`;
                return (
                  <div key={inv.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 text-xs space-y-1.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-semibold text-white truncate">
                        {inv.email} ({t.role(inv.role)})
                      </span>
                      <span className="shrink-0 text-[10px] font-medium text-emerald-300">
                        {t.invitationStatus(inv.status)}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2">
                      <div className="font-mono text-[11px] text-indigo-300 truncate">{fullLink}</div>
                      <button
                        type="button"
                        onClick={() => {
                          navigator.clipboard?.writeText(fullLink);
                          setCopiedInviteId(inv.id);
                          setTimeout(() => setCopiedInviteId(""), 2000);
                        }}
                        className="shrink-0 whitespace-nowrap inline-flex items-center gap-1 text-[11px] font-medium text-indigo-400 hover:text-indigo-300"
                      >
                        {copiedInviteId === inv.id ? (
                          <CheckCircle2 className="h-3.5 w-3.5" />
                        ) : (
                          <Copy className="h-3.5 w-3.5" />
                        )}
                        {copiedInviteId === inv.id ? "Copied" : "Copy"}
                      </button>
                    </div>
                  </div>
                );
              })
            )}
          </div>
        </div>
      </div>

      {/* Advisory Teams (for Client Manager RBAC Scoping) */}
      <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="min-w-0 flex-1">
            <h2 className="text-base font-semibold text-white flex items-center gap-2">
              <Users className="h-4 w-4 text-sky-400 shrink-0" /> Advisory Teams (Client Access Scoping)
            </h2>
            <p className="text-xs text-slate-400 mt-0.5">
              Group members into teams and link teams to clients so Client Managers strictly see their assigned team&apos;s clients.
            </p>
          </div>
          {can("eval:team:manage") && (
            <button
              onClick={() => setEditingTeam({ name: "", description: "", memberIds: [] })}
              className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-4 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-3.5 w-3.5" /> Create Team
            </button>
          )}
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {teams.map((tm) => {
            const teamMembers = members.filter((m) => tm.memberIds?.includes(m.userId));
            return (
              <div
                key={tm.id}
                className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 flex items-start justify-between gap-4"
              >
                <div className="min-w-0 flex-1 space-y-2">
                  <div>
                    <div className="text-sm font-semibold text-white">{tm.name}</div>
                    {tm.description && <div className="text-xs text-slate-400 mt-0.5">{tm.description}</div>}
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span className="text-[11px] font-medium text-indigo-300">
                      {teamMembers.length} member{teamMembers.length === 1 ? "" : "s"}
                    </span>
                    {teamMembers.map((m) => (
                      <span
                        key={m.userId}
                        className="rounded bg-slate-800 border border-slate-700 px-2 py-0.5 text-[10px] text-slate-300"
                      >
                        {m.userName}
                      </span>
                    ))}
                  </div>
                </div>
                {can("eval:team:manage") && (
                  <button
                    onClick={() => setEditingTeam(tm)}
                    className="shrink-0 whitespace-nowrap rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs text-slate-200"
                  >
                    Edit Team
                  </button>
                )}
              </div>
            );
          })}
        </div>
      </div>

      {/* Per-User Permission Overrides */}
      <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
        <div className="space-y-1">
          <h2 className="text-base font-semibold text-white flex items-center gap-2">
            <ShieldAlert className="h-4 w-4 text-amber-400" /> Per-User Permission Overrides (Allow / Explicit Deny)
          </h2>
          <p className="text-xs text-slate-400">
            Grant fine-grained exceptions or apply Explicit Deny overrides on top of a user&apos;s organization role.
          </p>
        </div>

        {can("eval:rbac:manage") && (
          <form onSubmit={addOverride} className="grid grid-cols-1 sm:grid-cols-4 gap-2">
            <select
              value={overrideForm.userId}
              onChange={(e) => setOverrideForm({ ...overrideForm, userId: e.target.value })}
              className="rounded-xl bg-slate-950 border border-slate-800 px-2.5 py-2 text-xs text-white"
            >
              {members.map((m) => (
                <option key={m.userId} value={m.userId}>
                  {m.userName}
                </option>
              ))}
            </select>
            <select
              value={overrideForm.action}
              onChange={(e) => setOverrideForm({ ...overrideForm, action: e.target.value })}
              className="rounded-xl bg-slate-950 border border-slate-800 px-2.5 py-2 text-xs text-white sm:col-span-2"
            >
              {rbac.catalog.map((c) => (
                <option key={c.action} value={c.action}>
                  {c.description} ({c.action})
                </option>
              ))}
            </select>
            <div className="flex gap-2">
              <select
                value={overrideForm.effect}
                onChange={(e) => setOverrideForm({ ...overrideForm, effect: e.target.value as "Allow" | "Deny" })}
                className="flex-1 rounded-xl bg-slate-950 border border-slate-800 px-2.5 py-2 text-xs text-white"
              >
                <option value="Allow">Allow</option>
                <option value="Deny">Deny</option>
              </select>
              <button
                type="submit"
                className="shrink-0 whitespace-nowrap rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
              >
                Add Override
              </button>
            </div>
          </form>
        )}

        <div className="space-y-2">
          {rbac.overrides.length === 0 ? (
            <div className="text-xs text-slate-500">No per-user overrides configured in this organization.</div>
          ) : (
            rbac.overrides.map((ov) => {
              const mem = members.find((m) => m.userId === ov.userId);
              const cat = rbac.catalog.find((c) => c.action === ov.action);
              return (
                <div
                  key={ov.id}
                  className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 flex items-center justify-between gap-3 text-xs"
                >
                  <div className="min-w-0">
                    <span className="font-semibold text-white">{mem?.userName || ov.userId}</span> •{" "}
                    <span className="text-slate-300">{cat ? `${cat.description} (${ov.action})` : ov.action}</span>
                  </div>
                  <div className="flex items-center gap-2.5 shrink-0">
                    <span
                      className={`rounded-md border px-2 py-0.5 text-[11px] font-semibold ${
                        ov.effect === "Deny"
                          ? "bg-rose-950 border-rose-800 text-rose-300"
                          : "bg-emerald-950 border-emerald-800 text-emerald-300"
                      }`}
                    >
                      {ov.effect}
                    </span>
                    {can("eval:rbac:manage") && (
                      <button onClick={() => removeOverride(ov.id)} className="text-rose-400 hover:text-rose-300">
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </div>
                </div>
              );
            })
          )}
        </div>
      </div>

      {/* Team Modal */}
      {editingTeam && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveTeam}
            className="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">{editingTeam.id ? "Edit Team" : "Create Team"}</h3>
              <button type="button" onClick={() => setEditingTeam(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Team Name *</label>
              <input
                required
                value={editingTeam.name || ""}
                onChange={(e) => setEditingTeam({ ...editingTeam, name: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Description</label>
              <input
                value={editingTeam.description || ""}
                onChange={(e) => setEditingTeam({ ...editingTeam, description: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <div className="text-xs font-semibold text-slate-300 mb-2">Team Members</div>
              <div className="space-y-1.5 max-h-40 overflow-y-auto">
                {members.map((m) => (
                  <label key={m.userId} className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={editingTeam.memberIds?.includes(m.userId) || false}
                      onChange={() => {
                        const cur = editingTeam.memberIds || [];
                        const next = cur.includes(m.userId) ? cur.filter((x) => x !== m.userId) : [...cur, m.userId];
                        setEditingTeam({ ...editingTeam, memberIds: next });
                      }}
                    />
                    {m.userName} ({t.role(m.role)})
                  </label>
                ))}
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
              <button
                type="submit"
                className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
              >
                Save Team
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
