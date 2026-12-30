import React, { useEffect, useState } from "react";
import { ArrowRight, Bot, Building2, KeyRound, Shield, Users } from "lucide-react";
import { apiRequest } from "../api/client";
import { useI18n } from "../i18n";
import type { Organization, SSOProviderSummary } from "../types";

interface Props {
  orgId: string;
  can: (action: string) => boolean;
  onNavigate?: (path: string) => void;
  onOrganizationUpdated?: () => void;
}

export function OrgSettingsPage({ orgId, can, onNavigate, onOrganizationUpdated }: Props) {
  const t = useI18n();
  const [org, setOrg] = useState<Organization | null>(null);
  const [ssoProviders, setSsoProviders] = useState<SSOProviderSummary[]>([]);
  const [rbacPolicies, setRbacPolicies] = useState<
    { policyName: string; policyDocument: { statement: { sid: string; effect: string; actions: string[]; resource: string }[] } }[]
  >([]);

  const [ssoDomainsInput, setSsoDomainsInput] = useState("");
  const [maxAgentsPerTeam, setMaxAgentsPerTeam] = useState(5);
  const [maxDebateRounds, setMaxDebateRounds] = useState(5);
  const [statusMsg, setStatusMsg] = useState("");

  async function load() {
    const [o, rb, sso] = await Promise.all([
      apiRequest<Organization>(`/api/orgs/${orgId}`, {}, orgId),
      apiRequest<any>(`/api/orgs/${orgId}/rbac`, {}, orgId),
      apiRequest<{ providers: SSOProviderSummary[] }>(`/api/orgs/${orgId}/sso/providers`, {}, orgId),
    ]);
    setOrg(o);
    setSsoDomainsInput((o.allowedSsoDomains || []).join(", "));
    setMaxAgentsPerTeam(o.aiSettings?.maxAgentsPerTeam || 5);
    setMaxDebateRounds(o.aiSettings?.maxDebateRounds || 5);
    setRbacPolicies(rb?.policies || []);
    setSsoProviders(sso.providers || []);
  }

  useEffect(() => {
    load();
  }, [orgId]);

  async function saveOrgSettings(e: React.FormEvent) {
    e.preventDefault();
    if (!org) return;
    await apiRequest(
      `/api/orgs/${orgId}`,
      {
        method: "PATCH",
        body: JSON.stringify({
          name: org.name,
          allowedSsoDomains: ssoDomainsInput
            .split(",")
            .map((s) => s.trim().toLowerCase())
            .filter(Boolean),
          aiSettings: {
            maxAgentsPerTeam: Number(maxAgentsPerTeam) || 5,
            maxDebateRounds: Number(maxDebateRounds) || 5,
            defaultTeamTemplateId: org.aiSettings?.defaultTeamTemplateId || "",
          },
        }),
      },
      orgId
    );
    setStatusMsg("Organization, SSO & AI guardrail settings saved.");
    setTimeout(() => setStatusMsg(""), 2500);
    await load();
    onOrganizationUpdated?.();
  }

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">Organization &amp; Security</h1>
          <p className="text-sm text-slate-400 mt-0.5">
            Company workspace profile, enterprise OAuth/OIDC SSO domain policies, and YAML role policy definitions.
          </p>
        </div>
        {onNavigate && (
          <button
            type="button"
            onClick={() => onNavigate("/users")}
            className="inline-flex items-center gap-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 text-xs font-medium text-slate-200 transition"
          >
            <Users className="h-3.5 w-3.5 text-indigo-300" /> Manage Users &amp; Teams <ArrowRight className="h-3.5 w-3.5" />
          </button>
        )}
      </div>

      {statusMsg && (
        <div className="rounded-xl bg-emerald-950/70 border border-emerald-800 px-4 py-2.5 text-xs text-emerald-200">
          {statusMsg}
        </div>
      )}

      {/* Org Profile & SSO Status */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {org && (
          <form onSubmit={saveOrgSettings} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
            <h2 className="text-base font-semibold text-white flex items-center gap-2">
              <Building2 className="h-4 w-4 text-indigo-400" /> Organization Profile &amp; SSO Domains
            </h2>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Organization Name</label>
              <input
                disabled={!can("eval:org:manage")}
                value={org.name}
                onChange={(e) => setOrg({ ...org, name: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Workspace Slug</label>
              <input
                disabled
                value={org.slug}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs font-mono text-slate-400"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">
                Allowed SSO Email Domains (users signing in via SSO with matching domain auto-join this organization)
              </label>
              <input
                disabled={!can("eval:org:manage")}
                value={ssoDomainsInput}
                onChange={(e) => setSsoDomainsInput(e.target.value)}
                placeholder="apex.io, enterprise-partner.com"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <div className="pt-3 border-t border-slate-800 space-y-3">
              <div className="text-xs font-semibold text-white flex items-center gap-1.5">
                <Bot className="h-3.5 w-3.5 text-indigo-400" /> AI Team Execution &amp; AutoGen Guardrails
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs text-slate-300 mb-1">Max Agents per AI Team (2–12)</label>
                  <input
                    type="number"
                    min={2}
                    max={12}
                    disabled={!can("eval:org:manage")}
                    value={maxAgentsPerTeam}
                    onChange={(e) => setMaxAgentsPerTeam(Number(e.target.value))}
                    className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                  />
                </div>
                <div>
                  <label className="block text-xs text-slate-300 mb-1">Max AutoGen Debate Rounds (1–10)</label>
                  <input
                    type="number"
                    min={1}
                    max={10}
                    disabled={!can("eval:org:manage")}
                    value={maxDebateRounds}
                    onChange={(e) => setMaxDebateRounds(Number(e.target.value))}
                    className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                  />
                </div>
              </div>
            </div>

            {can("eval:org:manage") && (
              <button
                type="submit"
                className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white"
              >
                Save Organization Settings
              </button>
            )}
          </form>
        )}

        <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-3">
          <h2 className="text-base font-semibold text-white flex items-center gap-2">
            <KeyRound className="h-4 w-4 text-emerald-400" /> Enterprise OAuth 2.0 / OIDC PKCE SSO Providers
          </h2>
          <p className="text-xs text-slate-400">
            Configured via server environment (`OAUTH_GOOGLE_*`, `OAUTH_OKTA_*`, `OAUTH_MICROSOFT_*`, `OAUTH_GITHUB_*`).
          </p>
          <div className="space-y-2">
            {ssoProviders.map((p) => (
              <div
                key={p.id}
                className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 flex items-center justify-between gap-3"
              >
                <div className="min-w-0">
                  <div className="text-xs font-semibold text-white">{p.displayName}</div>
                  <div className="text-[11px] font-mono text-slate-500 truncate">{p.callbackUrl}</div>
                </div>
                <span
                  className={`shrink-0 whitespace-nowrap text-[10px] font-medium rounded-full px-2.5 py-0.5 border ${
                    p.enabled && p.configured
                      ? "bg-emerald-950 border-emerald-700 text-emerald-300"
                      : "bg-slate-900 border-slate-700 text-slate-400"
                  }`}
                >
                  {p.enabled && p.configured ? "Enabled" : "Not Configured"}
                </span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Organization-Level YAML Role Policies */}
      <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
        <div className="space-y-1">
          <h2 className="text-base font-semibold text-white flex items-center gap-2">
            <Shield className="h-4 w-4 text-violet-400" /> Organization Role Policies (Deny-Override Model)
          </h2>
          <p className="text-xs text-slate-400">
            Baseline YAML role definitions applied across this organization (`Explicit Deny` &gt; `Explicit Allow` &gt; `Implicit Deny`). Per-user overrides are managed under Users &amp; Teams.
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {rbacPolicies.map((p) => (
            <div key={p.policyName} className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 space-y-2">
              <div className="text-xs font-semibold text-indigo-300">{t.policyName(p.policyName)}</div>
              <div className="space-y-1.5">
                {p.policyDocument.statement.map((st, idx) => (
                  <div key={idx} className="text-[11px] text-slate-400 leading-relaxed">
                    <span
                      className={
                        st.effect === "Deny" ? "text-rose-400 font-semibold" : "text-emerald-400 font-semibold"
                      }
                    >
                      [{st.effect}]
                    </span>{" "}
                    {st.sid} ({t.resourceScope(st.resource)}) — {st.actions.slice(0, 4).join(", ")}
                    {st.actions.length > 4 ? ` +${st.actions.length - 4} more` : ""}
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
