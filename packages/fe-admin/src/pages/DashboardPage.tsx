import React, { useEffect, useState } from "react";
import {
  Briefcase,
  Building2,
  CalendarClock,
  CheckCircle2,
  Cpu,
  FileCheck2,
  ArrowUpRight,
  RefreshCw,
} from "lucide-react";
import { apiRequest } from "../api/client";
import { formatLabel } from "../i18n";
import { PROCUREMENT_STAGES, type Client, type DashboardOverview } from "../types";

interface Props {
  orgId: string;
  selectedClient: Client | null;
  initialDashboard: DashboardOverview | null;
  onNavigate: (path: string) => void;
}

export function DashboardPage({ orgId, selectedClient, initialDashboard, onNavigate }: Props) {
  const [data, setData] = useState<DashboardOverview | null>(initialDashboard);
  const [loading, setLoading] = useState(!initialDashboard);
  const skipInitialFetch = React.useRef(Boolean(initialDashboard));

  async function load() {
    setLoading(true);
    try {
      const qs = selectedClient ? `?clientId=${encodeURIComponent(selectedClient.id)}` : "";
      const res = await apiRequest<DashboardOverview>(`/api/orgs/${orgId}/dashboard${qs}`, {}, orgId);
      setData(res);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    if (skipInitialFetch.current) {
      skipInitialFetch.current = false;
      return;
    }
    load();
  }, [orgId, selectedClient?.id]);

  if (!data && loading) {
    return <div className="p-8 text-sm text-slate-400">Loading organization metrics...</div>;
  }
  if (!data) return null;

  const stats = [
    {
      label: selectedClient ? "Focused Client" : "Visible Clients",
      value: selectedClient ? 1 : data.totalClients,
      sub: selectedClient ? selectedClient.name : undefined,
      icon: Building2,
      tone: "text-sky-400 bg-sky-500/10 border-sky-500/20",
      link: "/clients",
    },
    { label: "Active Contracts", value: data.activeContracts, icon: FileCheck2, tone: "text-emerald-400 bg-emerald-500/10 border-emerald-500/20", link: "/contracts" },
    { label: "Open Procurements", value: data.activeProcurements, icon: Briefcase, tone: "text-indigo-400 bg-indigo-500/10 border-indigo-500/20", link: "/procurements" },
    { label: "Completed AI Dossiers", value: data.completedEvaluations, sub: data.pendingEvaluations > 0 ? `${data.pendingEvaluations} queued/running` : "Queue idle", icon: Cpu, tone: "text-violet-400 bg-violet-500/10 border-violet-500/20", link: "/procurements" },
  ];

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div className="flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-bold text-white tracking-tight">Executive Operations Overview</h1>
            {selectedClient && (
              <span className="rounded-full bg-indigo-500/15 border border-indigo-500/30 px-3 py-0.5 text-xs font-semibold text-indigo-300">
                {selectedClient.name}
              </span>
            )}
          </div>
          <p className="text-sm text-slate-400 mt-0.5">
            {selectedClient
              ? `Client-scoped evaluation throughput, candidate stage progression, and scheduled meetings for ${selectedClient.name}.`
              : "Live worker-pod evaluation throughput, candidate stage progression, and upcoming client meetings."}
          </p>
        </div>
        <button
          onClick={load}
          className="inline-flex items-center gap-2 rounded-xl bg-slate-900 hover:bg-slate-800 border border-slate-800 px-3.5 py-2 text-xs font-medium text-slate-300"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} /> Refresh
        </button>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {stats.map((st) => {
          const Icon = st.icon;
          return (
            <button
              key={st.label}
              onClick={() => onNavigate(st.link)}
              className="h-full flex flex-col justify-between text-left rounded-2xl bg-slate-900/70 hover:bg-slate-900 border border-slate-800/90 p-5 transition group"
            >
              <div className="w-full flex items-center justify-between gap-2">
                <div className={`h-10 w-10 rounded-xl border flex items-center justify-center shrink-0 ${st.tone}`}>
                  <Icon className="h-5 w-5" />
                </div>
                <div className="flex items-center gap-2">
                  {st.sub && (
                    <span className="rounded-full bg-indigo-500/10 border border-indigo-500/25 px-2.5 py-0.5 text-xs font-medium text-indigo-300">
                      {st.sub}
                    </span>
                  )}
                  <ArrowUpRight className="h-4 w-4 text-slate-600 group-hover:text-slate-300 transition shrink-0" />
                </div>
              </div>
              <div className="mt-5">
                <div className="text-3xl font-bold text-white leading-none">{st.value}</div>
                <div className="text-sm font-medium text-slate-300 mt-2">{st.label}</div>
              </div>
            </button>
          );
        })}
      </div>

      {/* Procurement Stage Funnel */}
      <div className="rounded-2xl bg-slate-900/60 border border-slate-800 p-6">
        <div className="flex items-center justify-between mb-4">
          <div>
            <h2 className="text-sm font-semibold text-white">Candidate Company Procurement Pipeline</h2>
            <p className="text-xs text-slate-400">Tracks companies from initial AI screening through due diligence, negotiation, and final procurement.</p>
          </div>
          <button
            onClick={() => onNavigate("/procurements")}
            className="text-xs text-indigo-400 hover:text-indigo-300 font-medium"
          >
            Open Procurements →
          </button>
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-3">
          {PROCUREMENT_STAGES.map((stg) => (
            <div key={stg.key} className="rounded-xl bg-slate-950/70 border border-slate-800/80 p-3.5">
              <div className="text-2xl font-bold text-white">{data.stageBreakdown[stg.key] || 0}</div>
              <div className="mt-1.5">
                <span className={`inline-block text-[11px] px-2 py-0.5 rounded-md border ${stg.badgeClass}`}>
                  {stg.label}
                </span>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Bottom 2 columns: Recent AI Team Runs + Upcoming Scheduled Meetings */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="rounded-2xl bg-slate-900/60 border border-slate-800 p-6">
          <h2 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
            <Cpu className="h-4 w-4 text-indigo-400" /> Recent AI Team Evaluation Runs
          </h2>
          {data.recentEvaluations.length === 0 ? (
            <div className="text-xs text-slate-500 py-6 text-center">No AI evaluations queued yet.</div>
          ) : (
            <div className="space-y-3">
              {data.recentEvaluations.map((ev) => (
                <button
                  key={ev.id}
                  onClick={() => onNavigate(`/procurements/${ev.procurementId}`)}
                  className="w-full text-left rounded-xl bg-slate-950/70 hover:bg-slate-950 border border-slate-800/80 p-3.5 flex items-center justify-between gap-4 transition"
                >
                  <div>
                    <div className="text-sm font-medium text-white">{ev.companyName || ev.companyId}</div>
                    <div className="text-xs text-slate-400 mt-0.5 line-clamp-1">
                      {ev.executiveSummary || `Worker status: ${formatLabel.evalStatus(ev.status)}${ev.workerId ? ` (${ev.workerId})` : ""}`}
                    </div>
                  </div>
                  <div className="text-right shrink-0">
                    {ev.overallScore !== undefined ? (
                      <div className="inline-flex items-center gap-1.5 rounded-lg bg-emerald-500/10 border border-emerald-500/30 px-2.5 py-1 text-xs font-semibold text-emerald-300">
                        <CheckCircle2 className="h-3.5 w-3.5" />
                        {ev.overallScore}/100 • {formatLabel.verdict(ev.verdict)}
                      </div>
                    ) : (
                      <span className="inline-block rounded-lg bg-amber-500/10 border border-amber-500/30 px-2.5 py-1 text-xs font-medium text-amber-300">
                        {formatLabel.evalStatus(ev.status)}
                      </span>
                    )}
                  </div>
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="rounded-2xl bg-slate-900/60 border border-slate-800 p-6">
          <h2 className="text-sm font-semibold text-white mb-4 flex items-center gap-2">
            <CalendarClock className="h-4 w-4 text-emerald-400" /> Upcoming Procurement Meetings
          </h2>
          {data.upcomingMeetings.length === 0 ? (
            <div className="text-xs text-slate-500 py-6 text-center">No scheduled meetings.</div>
          ) : (
            <div className="space-y-3">
              {data.upcomingMeetings.map((mtg) => (
                <button
                  key={mtg.id}
                  onClick={() => onNavigate(`/procurements/${mtg.procurementId}`)}
                  className="w-full text-left rounded-xl bg-slate-950/70 hover:bg-slate-950 border border-slate-800/80 p-3.5 transition"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm font-medium text-white">{mtg.title}</span>
                    {mtg.companyName && (
                      <span className="text-[11px] rounded-md bg-indigo-500/10 border border-indigo-500/30 px-2 py-0.5 text-indigo-300">
                        {mtg.companyName}
                      </span>
                    )}
                  </div>
                  <div className="text-xs text-slate-400 mt-1">
                    {new Date(mtg.startTime).toLocaleString()} • {mtg.location || "Virtual"}
                  </div>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
