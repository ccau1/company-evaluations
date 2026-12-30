import React, { useState } from "react";
import { ShieldCheck, KeyRound, Sparkles, Building2, ArrowRight } from "lucide-react";
import { apiRequest } from "../api/client";
import { ThemeSwitcher } from "../theme";
import type { AuthConfig, SessionEnvelope } from "../types";

interface Props {
  authConfig: AuthConfig;
  inviteToken?: string;
  ssoError?: string;
  onAuthenticated: (session: SessionEnvelope) => void;
}

const DEMO_PERSONAS = [
  { label: "Org Admin", email: "admin@apex.io", pw: "admin123", desc: "Full org, RBAC, models & sectors" },
  { label: "Client Manager", email: "manager@apex.io", pw: "manager123", desc: "Scoped to FinTech Deal Desk clients" },
  { label: "Analyst", email: "analyst@apex.io", pw: "analyst123", desc: "Run AI teams, notes & pipeline" },
  { label: "Viewer", email: "viewer@apex.io", pw: "viewer123", desc: "Read-only executive audit view" },
];

export function LoginPage({ authConfig, inviteToken, ssoError, onAuthenticated }: Props) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("admin@apex.io");
  const [password, setPassword] = useState("admin123");
  const [name, setName] = useState("");
  const [orgName, setOrgName] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(ssoError || "");

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const endpoint = mode === "login" ? "/api/auth/login" : "/api/auth/register";
      const payload =
        mode === "login"
          ? { identifier: email, password, inviteToken }
          : { email, password, name, organizationName: orgName, inviteToken };
      const session = await apiRequest<SessionEnvelope>(endpoint, {
        method: "POST",
        body: JSON.stringify(payload),
      });
      onAuthenticated(session);
    } catch (err: any) {
      setError(err.message || "Authentication failed");
    } finally {
      setLoading(false);
    }
  }

  async function quickLogin(demoEmail: string, demoPw: string) {
    setEmail(demoEmail);
    setPassword(demoPw);
    setError("");
    setLoading(true);
    try {
      const session = await apiRequest<SessionEnvelope>("/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ identifier: demoEmail, password: demoPw, inviteToken }),
      });
      onAuthenticated(session);
    } catch (err: any) {
      setError(err.message || "Demo sign-in failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen bg-slate-950 flex flex-col lg:flex-row">
      {/* Left Brand Showcase */}
      <div className="lg:w-1/2 p-10 lg:p-16 flex flex-col justify-between bg-gradient-to-br from-indigo-950/60 via-slate-950 to-slate-900 border-b lg:border-b-0 lg:border-r border-slate-800/80">
        <div className="flex items-center gap-3">
          <div className="h-10 w-10 rounded-xl bg-indigo-500/20 border border-indigo-400/40 flex items-center justify-center text-indigo-300">
            <ShieldCheck className="h-5 w-5" />
          </div>
          <div>
            <div className="font-semibold tracking-tight text-white">ProcureAI Command</div>
            <div className="text-xs text-slate-400">Multi-Org Vendor Evaluation & Procurement OS</div>
          </div>
        </div>

        <div className="my-12 max-w-xl space-y-6">
          <span className="inline-flex items-center gap-2 rounded-full bg-indigo-500/10 border border-indigo-500/30 px-3 py-1 text-xs font-medium text-indigo-300">
            <Sparkles className="h-3.5 w-3.5" /> Bounded AI Evaluation Teams + Full Procurement Pipeline
          </span>
          <h1 className="text-3xl lg:text-4xl font-bold tracking-tight text-white leading-tight">
            Evaluate vendors with sector-calibrated AI teams and guide clients through procurement.
          </h1>
          <p className="text-slate-400 text-sm leading-relaxed">
            Isolated by organization with enterprise SSO, Safetrack-grade YAML RBAC & client/team scoping, Lemon-style multi-model routing, and password-protected external client data rooms.
          </p>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
            {DEMO_PERSONAS.map((p) => (
              <button
                key={p.email}
                type="button"
                onClick={() => quickLogin(p.email, p.pw)}
                className="text-left p-3.5 rounded-xl bg-slate-900/80 hover:bg-slate-800/90 border border-slate-800 hover:border-indigo-500/50 transition group"
              >
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold text-indigo-300">{p.label}</span>
                  <ArrowRight className="h-3.5 w-3.5 text-slate-500 group-hover:text-indigo-400 transition" />
                </div>
                <div className="text-xs text-slate-300 font-mono mt-0.5">{p.email}</div>
                <div className="text-[11px] text-slate-500 mt-1">{p.desc}</div>
              </button>
            ))}
          </div>
        </div>

        <div className="text-xs text-slate-500">
          Hexagonal Go Control Plane • Multi-Pod EKS Worker Queue • React 19 Vite SSR
        </div>
      </div>

      {/* Right Auth Card */}
      <div className="lg:w-1/2 relative flex items-center justify-center p-8 lg:p-16">
        <div className="absolute top-6 right-6">
          <ThemeSwitcher variant="pill" />
        </div>
        <div className="w-full max-w-md bg-slate-900/70 border border-slate-800 rounded-2xl p-8 shadow-2xl">
          {inviteToken && (
            <div className="mb-5 rounded-xl bg-emerald-950/60 border border-emerald-700/50 p-3 text-xs text-emerald-200">
              Organization invitation token detected. Sign in or register below to join automatically.
            </div>
          )}

          <div className="mb-6 space-y-1">
            <h2 className="text-xl font-semibold text-white">
              {mode === "login"
                ? "Sign in to your organization"
                : inviteToken
                ? "Accept organization invitation"
                : "Set up a new company organization"}
            </h2>
            <p className="text-xs text-slate-400">
              {mode === "login"
                ? "Access your company's isolated procurement and evaluation workspace."
                : inviteToken
                ? "Create your user credentials to join the invited workspace."
                : "Provision a dedicated multi-tenant workspace for a new company adopting ProcureAI."}
            </p>
          </div>

          {error && (
            <div className="mb-5 rounded-xl bg-rose-950/70 border border-rose-800/80 px-4 py-3 text-xs text-rose-200">
              {error}
            </div>
          )}

          {authConfig.providers.length > 0 && (
            <div className="space-y-2.5 mb-6">
              {authConfig.providers.map((p) => (
                <a
                  key={p.id}
                  href={`/api/auth/sso/${encodeURIComponent(p.id)}${inviteToken ? `?invite=${encodeURIComponent(inviteToken)}` : ""}`}
                  className="w-full flex items-center justify-center gap-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-4 py-2.5 text-sm font-medium text-white transition"
                >
                  <Building2 className="h-4 w-4 text-indigo-400" />
                  Continue with {p.displayName}
                </a>
              ))}
              {authConfig.localEnabled && (
                <div className="relative py-2 text-center">
                  <span className="text-[11px] uppercase tracking-wider text-slate-500 bg-slate-900 px-2">
                    or password credentials
                  </span>
                </div>
              )}
            </div>
          )}

          {authConfig.localEnabled && (
            <form onSubmit={handleSubmit} className="space-y-4">
              {mode === "register" && (
                <>
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1.5">Full Name</label>
                    <input
                      required
                      value={name}
                      onChange={(e) => setName(e.target.value)}
                      placeholder="Alex Rivera"
                      className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white focus:border-indigo-500 focus:outline-none"
                    />
                  </div>
                  {!inviteToken && (
                    <div>
                      <label className="block text-xs font-medium text-slate-300 mb-1.5">Company / Organization Name</label>
                      <input
                        required
                        value={orgName}
                        onChange={(e) => setOrgName(e.target.value)}
                        placeholder="Meridian Sourcing Group"
                        className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white focus:border-indigo-500 focus:outline-none"
                      />
                    </div>
                  )}
                </>
              )}

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1.5">Email or Username</label>
                <input
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="admin@apex.io"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white focus:border-indigo-500 focus:outline-none"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1.5">Password</label>
                <input
                  required
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white focus:border-indigo-500 focus:outline-none"
                />
              </div>

              <button
                type="submit"
                disabled={loading}
                className="w-full flex items-center justify-center gap-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 px-4 py-2.5 text-sm font-semibold text-white shadow-lg shadow-indigo-600/20 transition"
              >
                <KeyRound className="h-4 w-4" />
                {loading
                  ? "Authenticating..."
                  : mode === "login"
                  ? "Sign In"
                  : inviteToken
                  ? "Join Organization"
                  : "Onboard Company Organization"}
              </button>

              <div className="pt-3 border-t border-slate-800 text-center text-xs text-slate-400">
                {mode === "login" ? (
                  inviteToken ? (
                    <>
                      Don&apos;t have an account yet?{" "}
                      <button
                        type="button"
                        onClick={() => setMode("register")}
                        className="text-indigo-400 hover:text-indigo-300 font-medium"
                      >
                        Create account to accept invite
                      </button>
                    </>
                  ) : (
                    <>
                      Adopting ProcureAI for a new company?{" "}
                      <button
                        type="button"
                        onClick={() => setMode("register")}
                        className="text-indigo-400 hover:text-indigo-300 font-medium"
                      >
                        Onboard a new organization
                      </button>
                    </>
                  )
                ) : (
                  <>
                    Already belong to an organization?{" "}
                    <button
                      type="button"
                      onClick={() => setMode("login")}
                      className="text-indigo-400 hover:text-indigo-300 font-medium"
                    >
                      Sign in
                    </button>
                  </>
                )}
              </div>
            </form>
          )}
        </div>
      </div>
    </div>
  );
}
