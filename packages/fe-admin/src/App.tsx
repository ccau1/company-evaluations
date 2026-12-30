import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowRight,
  Bot,
  Briefcase,
  Building2,
  Check,
  ChevronsUpDown,
  Cpu,
  FileCheck2,
  Layers,
  LayoutDashboard,
  LogOut,
  MailCheck,
  Menu,
  Settings,
  ShieldCheck,
  Users,
  X,
} from "lucide-react";
import { apiRequest } from "./api/client";
import type { Client, Organization, SessionEnvelope, SSRInitialState } from "./types";
import { LoginPage } from "./pages/LoginPage";
import { DashboardPage } from "./pages/DashboardPage";
import { ClientsPage } from "./pages/ClientsPage";
import { ContractsPage } from "./pages/ContractsPage";
import { ProcurementsPage } from "./pages/ProcurementsPage";
import { ProcurementDetailPage } from "./pages/ProcurementDetailPage";
import { SectorsRulesPage } from "./pages/SectorsRulesPage";
import { AITeamsPage } from "./pages/AITeamsPage";
import { ModelsPage } from "./pages/ModelsPage";
import { UsersTeamsPage } from "./pages/UsersTeamsPage";
import { OrgSettingsPage } from "./pages/OrgSettingsPage";
import { ClientScopeSelector } from "./components/ClientScopeSelector";
import { formatLabel } from "./i18n";
import { ThemeProvider, ThemeSwitcher } from "./theme";

export function App({ initialState }: { initialState: SSRInitialState }) {
  return (
    <ThemeProvider initialTheme={initialState.theme}>
      <AdminShell initialState={initialState} />
    </ThemeProvider>
  );
}

function AdminShell({ initialState }: { initialState: SSRInitialState }) {
  const [session, setSession] = useState<SessionEnvelope | null>(initialState.session);
  const [currentUrl, setCurrentUrl] = useState<string>(initialState.url || "/");
  const [onboardingOrgName, setOnboardingOrgName] = useState("");
  const [onboardingBusy, setOnboardingBusy] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [orgMenuOpen, setOrgMenuOpen] = useState(false);
  const orgMenuRef = useRef<HTMLDivElement>(null);

  const initialUrlClient = useMemo(() => {
    try {
      const sp = new URL(initialState.url || "/", "http://localhost").searchParams;
      const raw = sp.get("clientId") || sp.get("client") || "";
      if (raw && initialState.clients && !initialState.clients.some((c) => c.id === raw)) {
        return "";
      }
      return raw;
    } catch {
      return "";
    }
  }, [initialState.url, initialState.clients]);

  const [sidebarClients, setSidebarClients] = useState<Client[]>(initialState.clients || []);
  const [selectedClientId, setSelectedClientId] = useState<string>(initialUrlClient);

  useEffect(() => {
    const onPop = () => {
      const nextUrl = window.location.pathname + window.location.search;
      setCurrentUrl(nextUrl);
      try {
        const sp = new URL(window.location.href).searchParams;
        setSelectedClientId(sp.get("clientId") || sp.get("client") || "");
      } catch {
        setSelectedClientId("");
      }
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);

  useEffect(() => {
    if (!orgMenuOpen) return;
    const onDocDown = (e: MouseEvent) => {
      if (orgMenuRef.current && !orgMenuRef.current.contains(e.target as Node)) {
        setOrgMenuOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOrgMenuOpen(false);
    };
    document.addEventListener("mousedown", onDocDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDocDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [orgMenuOpen]);

  const withClientQuery = useCallback((target: string, clientIdVal: string) => {
    const u = new URL(target, "http://localhost");
    u.searchParams.delete("client");
    if (clientIdVal && u.pathname !== "/login") {
      u.searchParams.set("clientId", clientIdVal);
    } else {
      u.searchParams.delete("clientId");
    }
    return u.pathname + u.search;
  }, []);

  const loadSidebarClients = useCallback(
    async (orgId: string) => {
      try {
        const list = await apiRequest<Client[]>(`/api/orgs/${orgId}/clients`, {}, orgId);
        const safeList = list || [];
        setSidebarClients(safeList);
        setSelectedClientId((prev) => {
          if (!prev) return "";
          if (safeList.some((c) => c.id === prev)) return prev;
          // Remove invalid/inaccessible clientId from URL cleanly
          if (typeof window !== "undefined") {
            const cleaned = withClientQuery(window.location.pathname + window.location.search, "");
            window.history.replaceState({}, "", cleaned);
            setCurrentUrl(cleaned);
          }
          return "";
        });
      } catch {
        setSidebarClients([]);
      }
    },
    [withClientQuery]
  );

  useEffect(() => {
    if (session?.activeOrgId) {
      loadSidebarClients(session.activeOrgId);
    } else {
      setSidebarClients([]);
      setSelectedClientId("");
    }
  }, [session?.activeOrgId, loadSidebarClients]);

  function navigate(to: string, clientOverride?: string) {
    const effectiveClient = clientOverride !== undefined ? clientOverride : selectedClientId;
    const finalUrl = withClientQuery(to, effectiveClient);
    if (typeof window !== "undefined") {
      window.history.pushState({}, "", finalUrl);
    }
    setCurrentUrl(finalUrl);
    setMobileMenuOpen(false);
  }

  const parsed = useMemo(() => new URL(currentUrl, "http://localhost"), [currentUrl]);
  const pathname = parsed.pathname;
  const inviteToken = parsed.searchParams.get("invite") || undefined;
  const ssoError = parsed.searchParams.get("error") || undefined;

  const selectedClient = useMemo(
    () => sidebarClients.find((c) => c.id === selectedClientId) || null,
    [sidebarClients, selectedClientId]
  );

  function handleSelectClient(nextClientId: string) {
    setSelectedClientId(nextClientId);
    // When viewing a specific procurement detail and switching to another client, return to /procurements scoped to that client
    if (/^\/procurements\/[^/]+$/.test(pathname) && nextClientId) {
      navigate("/procurements", nextClientId);
    } else {
      navigate(pathname + parsed.search, nextClientId);
    }
  }

  function handleViewAllClients() {
    setSelectedClientId("");
    navigate("/clients", "");
  }

  const refreshSession = useCallback(async (orgId?: string) => {
    const qs = orgId ? `?orgId=${encodeURIComponent(orgId)}` : "";
    const refreshed = await apiRequest<SessionEnvelope>(`/api/auth/me${qs}`, {}, orgId);
    setSession(refreshed);
    return refreshed;
  }, []);

  async function switchOrganization(orgId: string) {
    setOrgMenuOpen(false);
    setSelectedClientId("");
    await refreshSession(orgId);
    navigate("/", "");
  }

  async function handleOnboardFirstOrg(e: React.FormEvent) {
    e.preventDefault();
    if (!onboardingOrgName.trim()) return;
    setOnboardingBusy(true);
    try {
      const created = await apiRequest<Organization>("/api/orgs", {
        method: "POST",
        body: JSON.stringify({ name: onboardingOrgName.trim() }),
      });
      setOnboardingOrgName("");
      await switchOrganization(created.id);
    } finally {
      setOnboardingBusy(false);
    }
  }

  async function handleLogout() {
    setOrgMenuOpen(false);
    await apiRequest("/api/auth/logout", { method: "POST" });
    setSession(null);
    setSelectedClientId("");
    navigate("/login", "");
  }

  const allowedSet = useMemo(() => new Set(session?.allowedActions || []), [session]);
  const can = (action: string) => allowedSet.has(action) || session?.user?.globalRole === "SUPER_ADMIN";

  if (!session) {
    return (
      <LoginPage
        authConfig={initialState.authConfig}
        inviteToken={inviteToken}
        ssoError={ssoError}
        onAuthenticated={(s) => {
          setSession(s);
          // Preserve deep-linked path & ?clientId=... when logging in from a shared URL
          const dest = pathname === "/login" ? "/" : pathname + parsed.search;
          navigate(dest, selectedClientId);
        }}
      />
    );
  }

  // Jira-style tenant onboarding gate: only shown when a newly authenticated user
  // is not yet a member of any company organization.
  if (session.organizations.length === 0 || !session.activeOrgId) {
    return (
      <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col items-center justify-center p-6">
        <div className="w-full max-w-lg rounded-2xl bg-slate-900/80 border border-slate-800 p-8 shadow-2xl space-y-6">
          <div className="flex items-center justify-between gap-3">
            <div className="flex items-center gap-3">
              <div className="h-10 w-10 rounded-xl bg-indigo-500/20 border border-indigo-400/40 flex items-center justify-center text-indigo-300">
                <ShieldCheck className="h-5 w-5" />
              </div>
              <div>
                <div className="text-base font-bold text-white">Welcome to ProcureAI</div>
                <div className="text-xs text-slate-400">Signed in as {session.user.email}</div>
              </div>
            </div>
            <ThemeSwitcher variant="pill" />
          </div>

          <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-4 space-y-1.5">
            <div className="text-xs font-semibold text-white flex items-center gap-2">
              <MailCheck className="h-4 w-4 text-emerald-400 shrink-0" />
              Joining your company&apos;s existing workspace?
            </div>
            <p className="text-xs text-slate-400 leading-relaxed">
              Ask your Organization Administrator to send you an invitation link or add your corporate email domain under{" "}
              <strong className="text-slate-200">Organization &amp; SSO Settings</strong>.
            </p>
          </div>

          <form onSubmit={handleOnboardFirstOrg} className="pt-2 border-t border-slate-800 space-y-4">
            <div className="space-y-1">
              <h2 className="text-sm font-semibold text-white">Or set up a new company organization</h2>
              <p className="text-xs text-slate-400 leading-relaxed">
                Create an isolated multi-tenant workspace for your company to manage clients, contracts, AI evaluation teams, and SSO members.
              </p>
            </div>
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1.5">Company / Organization Name *</label>
              <input
                required
                value={onboardingOrgName}
                onChange={(e) => setOnboardingOrgName(e.target.value)}
                placeholder="e.g. Meridian Sourcing Partners"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white"
              />
            </div>
            <div className="flex items-center justify-between gap-3 pt-1">
              <button
                type="button"
                onClick={handleLogout}
                className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 text-xs text-slate-300"
              >
                <LogOut className="h-3.5 w-3.5" /> Sign Out
              </button>
              <button
                type="submit"
                disabled={onboardingBusy}
                className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 px-4 py-2 text-xs font-semibold text-white"
              >
                Create Company Workspace <ArrowRight className="h-3.5 w-3.5" />
              </button>
            </div>
          </form>
        </div>
      </div>
    );
  }

  const activeOrg = session.organizations.find((o) => o.id === session.activeOrgId);
  const navSections = [
    {
      heading: "",
      items: [
        { path: "/", label: "Executive Overview", icon: LayoutDashboard },
        { path: "/clients", label: selectedClient ? "Client" : "Clients", icon: Building2 },
        { path: "/contracts", label: "Contracts & Plans", icon: FileCheck2 },
        { path: "/procurements", label: "Procurements", icon: Briefcase },
      ],
    },
    {
      heading: "System Management",
      items: [
        { path: "/sectors", label: "Sectors & Rules", icon: Layers },
        { path: "/ai-teams", label: "AI Teams & Agents", icon: Bot },
        { path: "/models", label: "Models Manager", icon: Cpu },
        { path: "/users", label: "Users & Teams", icon: Users },
        { path: "/organization", label: "Organization", icon: Settings },
      ],
    },
  ];

  const procDetailMatch = pathname.match(/^\/procurements\/([^/]+)$/);

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col md:flex-row">
      {/* Compact Mobile Top Bar (< md) */}
      <div className="md:hidden flex items-center justify-between bg-slate-900/95 border-b border-slate-800 px-4 py-3 sticky top-0 z-30">
        <div className="flex items-center gap-2.5 min-w-0">
          <div className="h-8 w-8 rounded-lg bg-indigo-500/20 border border-indigo-400/40 flex items-center justify-center text-indigo-300 shrink-0">
            <ShieldCheck className="h-4 w-4" />
          </div>
          <div className="min-w-0">
            <div className="text-sm font-bold text-white tracking-tight truncate">ProcureAI Command</div>
            <div className="text-[10px] text-slate-400 truncate">{activeOrg?.name}</div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <ThemeSwitcher variant="pill" />
          <button
            type="button"
            onClick={() => setMobileMenuOpen((v) => !v)}
            className="rounded-lg bg-slate-800 p-2 text-slate-200 hover:text-white"
            aria-label="Toggle navigation menu"
          >
            {mobileMenuOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>
      </div>

      {/* Sidebar (256px fixed width on md+, collapsible on mobile) */}
      <aside
        className={`${
          mobileMenuOpen ? "flex" : "hidden"
        } md:flex w-full md:w-64 md:sticky md:top-0 md:h-screen md:overflow-y-auto shrink-0 bg-slate-900/80 border-b md:border-b-0 md:border-r border-slate-800/90 p-4 flex-col justify-between z-20`}
      >
        <div className="space-y-4">
          {/* Brand + Passive Org Identity */}
          <div className="hidden md:flex items-center gap-2.5 px-1.5 pt-1">
            <div className="h-9 w-9 rounded-xl bg-indigo-500/20 border border-indigo-400/40 flex items-center justify-center text-indigo-300 shrink-0">
              <ShieldCheck className="h-5 w-5" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-bold text-white tracking-tight truncate">ProcureAI Command</div>
              <div className="text-[11px] text-slate-400 truncate">{activeOrg?.name || "Evaluation & Sourcing OS"}</div>
            </div>
          </div>

          {/* Searchable Client Scope Selector */}
          <ClientScopeSelector
            clients={sidebarClients}
            selectedClientId={selectedClientId}
            onSelectClient={handleSelectClient}
            onViewAllClients={handleViewAllClients}
          />

          {/* Navigation */}
          <nav className="space-y-3 pt-1">
            {navSections.map((sec, sIdx) => (
              <div
                key={sIdx}
                className={sIdx > 0 ? "pt-3 border-t border-slate-800/90 space-y-1" : "space-y-1"}
              >
                {sec.heading && (
                  <div className="px-3 pb-1 text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                    {sec.heading}
                  </div>
                )}
                {sec.items.map((item) => {
                  const Icon = item.icon;
                  const active =
                    item.path === "/"
                      ? pathname === "/"
                      : pathname === item.path || pathname.startsWith(item.path + "/");
                  return (
                    <button
                      key={item.path}
                      onClick={() => navigate(item.path)}
                      className={`w-full flex items-center justify-between gap-2 rounded-xl px-3 py-2.5 text-xs font-medium transition ${
                        active
                          ? "bg-indigo-600 text-white shadow-md shadow-indigo-600/20"
                          : "text-slate-400 hover:text-white hover:bg-slate-800/60"
                      }`}
                    >
                      <span className="flex items-center gap-3 min-w-0">
                        <Icon className="h-4 w-4 shrink-0" />
                        <span className="truncate">{item.label}</span>
                      </span>
                      {selectedClient && sIdx === 0 && item.path !== "/" && (
                        <span
                          className={`h-1.5 w-1.5 rounded-full shrink-0 ${
                            active ? "bg-white" : "bg-indigo-400"
                          }`}
                          title={`Scoped to ${selectedClient.name}`}
                        />
                      )}
                    </button>
                  );
                })}
              </div>
            ))}
          </nav>
        </div>

        {/* Bottom Account Button -> Popover Menu (Theme Switching, Org Management & Account) */}
        <div ref={orgMenuRef} className="relative pt-3 mt-4 border-t border-slate-800/80">
          {orgMenuOpen && (
            <div className="absolute bottom-full left-0 right-0 mb-2 z-40 rounded-2xl bg-slate-900 border border-slate-700 shadow-2xl p-2.5 space-y-2.5">
              {/* 1. Account Identity & Active Organization */}
              <div className="px-2 py-1.5 border-b border-slate-800 space-y-1">
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-semibold text-white truncate">{session.user.name}</span>
                  <span className="shrink-0 rounded-md bg-indigo-500/15 border border-indigo-500/30 px-1.5 py-0.5 text-[10px] font-medium text-indigo-300">
                    {formatLabel.role(session.activeOrgRole)}
                  </span>
                </div>
                <div className="text-[11px] text-slate-400 truncate">{session.user.email}</div>
                <div className="flex flex-wrap items-center gap-1.5 pt-0.5">
                  {activeOrg && (
                    <span className="inline-flex items-center gap-1 rounded bg-slate-800 border border-slate-700 px-1.5 py-0.5 text-[10px] text-slate-300 truncate max-w-full">
                      <Building2 className="h-2.5 w-2.5 text-indigo-400 shrink-0" />
                      <span className="truncate">{activeOrg.name}</span>
                    </span>
                  )}
                  {session.scopedToClient && (
                    <span className="inline-block rounded bg-amber-950 border border-amber-800/60 px-1.5 py-0.5 text-[10px] text-amber-300">
                      Team Scoped
                    </span>
                  )}
                </div>
              </div>

              {/* 2. Theme Switching (Compact Single-Row Dropdown) */}
              <div className="px-2 py-0.5 flex items-center justify-between gap-3">
                <span className="text-xs text-slate-400 shrink-0">Theme</span>
                <ThemeSwitcher variant="select" className="flex-1 min-w-0" />
              </div>

              {/* 3. Organization Administration (& Switcher ONLY if user belongs to >1 orgs) */}
              <div className="pt-2 border-t border-slate-800 space-y-1">
                {session.organizations.length > 1 && (
                  <div className="pb-1.5 mb-1 border-b border-slate-800/80 space-y-1">
                    <div className="px-2 pb-0.5 text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                      Switch Organization
                    </div>
                    <div className="max-h-32 overflow-y-auto space-y-0.5">
                      {session.organizations.map((o) => {
                        const isCurrent = o.id === session.activeOrgId;
                        return (
                          <button
                            key={o.id}
                            type="button"
                            onClick={() => switchOrganization(o.id)}
                            className={`w-full flex items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-xs text-left transition ${
                              isCurrent
                                ? "bg-indigo-600/20 text-indigo-200 font-semibold"
                                : "text-slate-300 hover:bg-slate-800 hover:text-white"
                            }`}
                          >
                            <span className="truncate">{o.name}</span>
                            {isCurrent && <Check className="h-3.5 w-3.5 text-indigo-400 shrink-0" />}
                          </button>
                        );
                      })}
                    </div>
                  </div>
                )}

                <button
                  type="button"
                  onClick={() => {
                    setOrgMenuOpen(false);
                    navigate("/organization");
                  }}
                  className="w-full flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs text-slate-300 hover:bg-slate-800 hover:text-white transition"
                >
                  <Settings className="h-3.5 w-3.5 text-slate-400" /> Manage Organization
                </button>
              </div>

              {/* 4. Sign Out */}
              <div className="pt-1.5 border-t border-slate-800">
                <button
                  type="button"
                  onClick={handleLogout}
                  className="w-full flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs font-medium text-rose-300 hover:bg-rose-950 transition"
                >
                  <LogOut className="h-3.5 w-3.5" /> Sign Out
                </button>
              </div>
            </div>
          )}

          <button
            type="button"
            onClick={() => setOrgMenuOpen((v) => !v)}
            aria-expanded={orgMenuOpen}
            className={`w-full flex items-center justify-between gap-2.5 rounded-xl border px-2.5 py-2 text-left transition ${
              orgMenuOpen
                ? "bg-slate-800/90 border-slate-700"
                : "bg-slate-950/60 hover:bg-slate-800/80 border-slate-800/90"
            }`}
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <div className="h-8 w-8 rounded-lg bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-xs font-bold text-indigo-300 shrink-0">
                {(session.user.name || session.user.email || "U")
                  .split(/\s+/)
                  .slice(0, 2)
                  .map((part) => part[0]?.toUpperCase() || "")
                  .join("")}
              </div>
              <div className="min-w-0">
                <div className="text-xs font-semibold text-white truncate">{session.user.name}</div>
                <div className="text-[11px] text-slate-400 truncate">{session.user.email}</div>
              </div>
            </div>
            <ChevronsUpDown className="h-3.5 w-3.5 text-slate-400 shrink-0" />
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 min-w-0 p-6 lg:p-10 max-w-7xl mx-auto w-full">
        {procDetailMatch ? (
          <ProcurementDetailPage
            orgId={session.activeOrgId}
            procurementId={procDetailMatch[1]}
            clientPortalUrl={initialState.clientPortalUrl}
            can={can}
            onNavigate={navigate}
          />
        ) : pathname === "/clients" ? (
          <ClientsPage
            orgId={session.activeOrgId}
            selectedClientId={selectedClientId}
            onSelectClient={handleSelectClient}
            onClientsChanged={() => loadSidebarClients(session.activeOrgId)}
            can={can}
            scopedToClient={session.scopedToClient}
            onNavigate={navigate}
          />
        ) : pathname === "/contracts" ? (
          <ContractsPage
            orgId={session.activeOrgId}
            selectedClient={selectedClient}
            onSelectClient={handleSelectClient}
            scopedToClient={session.scopedToClient}
            can={can}
            onNavigate={navigate}
          />
        ) : pathname === "/procurements" ? (
          <ProcurementsPage
            orgId={session.activeOrgId}
            selectedClient={selectedClient}
            onSelectClient={handleSelectClient}
            can={can}
            onNavigate={navigate}
          />
        ) : pathname === "/sectors" ? (
          <SectorsRulesPage orgId={session.activeOrgId} can={can} />
        ) : pathname === "/ai-teams" ? (
          <AITeamsPage orgId={session.activeOrgId} can={can} />
        ) : pathname === "/models" ? (
          <ModelsPage orgId={session.activeOrgId} can={can} />
        ) : pathname === "/users" ? (
          <UsersTeamsPage orgId={session.activeOrgId} can={can} />
        ) : pathname === "/organization" ? (
          <OrgSettingsPage
            orgId={session.activeOrgId}
            can={can}
            onNavigate={navigate}
            onOrganizationUpdated={() => refreshSession(session.activeOrgId)}
          />
        ) : (
          <DashboardPage
            orgId={session.activeOrgId}
            selectedClient={selectedClient}
            initialDashboard={
              selectedClientId === initialUrlClient && activeOrg?.id === initialState.session?.activeOrgId
                ? initialState.dashboard
                : null
            }
            onNavigate={navigate}
          />
        )}
      </main>
    </div>
  );
}
