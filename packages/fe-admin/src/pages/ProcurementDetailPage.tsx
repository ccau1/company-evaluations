import React, { useEffect, useState } from "react";
import {
  ArrowLeft,
  CalendarClock,
  CheckCircle2,
  Code2,
  Copy,
  Cpu,
  Download,
  ExternalLink,
  Eye,
  FileText,
  Link2,
  MessageSquarePlus,
  Paperclip,
  Play,
  Plus,
  RefreshCw,
  Settings2,
  ShieldAlert,
  Trash2,
  Upload,
  X,
} from "lucide-react";
import { apiRequest } from "../api/client";
import { formatLabel } from "../i18n";
import {
  CORE_RULE_DOMAINS,
  PROCUREMENT_STAGES,
  type CandidateCompany,
  type Client,
  type CompanyNote,
  type EvaluationRun,
  type ModelConfig,
  type Procurement,
  type ProcurementFile,
  type ProcurementStage,
  type ScheduledMeeting,
  type Sector,
  type ShareLink,
  type TeamTemplate,
} from "../types";

interface Props {
  orgId: string;
  procurementId: string;
  clientPortalUrl: string;
  can: (action: string) => boolean;
  onNavigate: (path: string) => void;
}

export function ProcurementDetailPage({
  orgId,
  procurementId,
  clientPortalUrl,
  can,
  onNavigate,
}: Props) {
  const [tab, setTab] = useState<"pipeline" | "evaluations" | "collaboration" | "sharing">("pipeline");
  const [proc, setProc] = useState<Procurement | null>(null);
  const [client, setClient] = useState<Client | null>(null);
  const [companies, setCompanies] = useState<CandidateCompany[]>([]);
  const [evaluations, setEvaluations] = useState<EvaluationRun[]>([]);
  const [notes, setNotes] = useState<CompanyNote[]>([]);
  const [meetings, setMeetings] = useState<ScheduledMeeting[]>([]);
  const [files, setFiles] = useState<ProcurementFile[]>([]);
  const [shareLinks, setShareLinks] = useState<ShareLink[]>([]);
  const [sectors, setSectors] = useState<Sector[]>([]);
  const [teamTemplates, setTeamTemplates] = useState<TeamTemplate[]>([]);
  const [models, setModels] = useState<ModelConfig[]>([]);
  const [editingMandate, setEditingMandate] = useState<Procurement | null>(null);
  const [runTeamChoice, setRunTeamChoice] = useState<string>("");

  const [selectedCompanyId, setSelectedCompanyId] = useState<string>("");
  const [selectedEval, setSelectedEval] = useState<EvaluationRun | null>(null);
  const [showStdJson, setShowStdJson] = useState<boolean>(false);
  const [reportModal, setReportModal] = useState<{
    fileId: string;
    fileName: string;
    mimeType: string;
    textContent?: string;
    loading?: boolean;
  } | null>(null);
  const [addingCompany, setAddingCompany] = useState(false);
  const [creatingShare, setCreatingShare] = useState(false);
  const [copiedToken, setCopiedToken] = useState("");
  const [error, setError] = useState("");

  // Forms
  const [compForm, setCompForm] = useState({
    name: "",
    website: "",
    country: "",
    sectorId: "",
    headcountRange: "100-250",
    estimatedDebtToEquity: "0.75",
    estimatedRunwayMonths: "24",
    yearsInMarket: "5",
    certsText: "SOC2 Type II, ISO 27001",
    backingSummary: "",
    marketConnectionNotes: "",
    additionalContext: "",
    autoEvaluate: true,
  });

  const [noteContent, setNoteContent] = useState("");
  const [noteFile, setNoteFile] = useState<File | null>(null);

  const [mtgForm, setMtgForm] = useState({
    companyId: "",
    title: "",
    agenda: "",
    meetingLink: "https://meet.example.com/procurement-sync",
    location: "Virtual",
    startTime: new Date(Date.now() + 86400000).toISOString().slice(0, 16),
    attendeesText: "",
  });

  const [shareForm, setShareForm] = useState({
    label: "Executive Client Procurement Data Room",
    password: "",
    expiresInDays: 30,
    allowDownload: true,
    includeCompanyScores: true,
    exposedFileIds: [] as string[],
  });

  async function loadWorkspace() {
    try {
      const [ws, rBundle, mRes] = await Promise.all([
        apiRequest<{
          procurement: Procurement;
          client: Client;
          companies: CandidateCompany[];
          evaluations: EvaluationRun[];
          notes: CompanyNote[];
          meetings: ScheduledMeeting[];
          files: ProcurementFile[];
          shareLinks: ShareLink[];
          teamTemplates?: TeamTemplate[];
        }>(`/api/orgs/${orgId}/procurements/${procurementId}`, {}, orgId),
        apiRequest<{ sectors: Sector[]; teamTemplates?: TeamTemplate[] }>(`/api/orgs/${orgId}/rules-bundle`, {}, orgId).catch(() => ({
          sectors: [],
          teamTemplates: [],
        })),
        apiRequest<{ models: ModelConfig[] }>(`/api/orgs/${orgId}/models`, {}, orgId).catch(() => ({ models: [] })),
      ]);
      setProc(ws.procurement);
      setClient(ws.client);
      setCompanies(ws.companies || []);
      setEvaluations(ws.evaluations || []);
      setNotes(ws.notes || []);
      setMeetings(ws.meetings || []);
      setFiles(ws.files || []);
      setShareLinks(ws.shareLinks || []);
      setSectors(rBundle.sectors || []);
      setTeamTemplates(ws.teamTemplates || rBundle.teamTemplates || []);
      setModels(mRes.models || []);
      if (!selectedCompanyId && ws.companies?.length > 0) {
        setSelectedCompanyId(ws.companies[0].id);
      }
      if (selectedEval) {
        const refreshed = (ws.evaluations || []).find((e) => e.id === selectedEval.id);
        if (refreshed) setSelectedEval(refreshed);
      }
    } catch (err: any) {
      setError(err.message);
    }
  }

  useEffect(() => {
    loadWorkspace();
  }, [orgId, procurementId]);

  // Auto-poll while any evaluation is PENDING or IN_PROGRESS
  useEffect(() => {
    const hasActive = evaluations.some((e) => e.status === "PENDING" || e.status === "IN_PROGRESS");
    if (!hasActive) return;
    const timer = setInterval(loadWorkspace, 2500);
    return () => clearInterval(timer);
  }, [evaluations, orgId, procurementId]);

  async function handleAddCompany(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/companies`,
        {
          method: "POST",
          body: JSON.stringify({
            name: compForm.name,
            website: compForm.website,
            country: compForm.country,
            sectorId: compForm.sectorId || proc?.defaultSectorId || "",
            headcountRange: compForm.headcountRange,
            estimatedDebtToEquity: compForm.estimatedDebtToEquity ? Number(compForm.estimatedDebtToEquity) : undefined,
            estimatedRunwayMonths: compForm.estimatedRunwayMonths ? Number(compForm.estimatedRunwayMonths) : undefined,
            yearsInMarket: compForm.yearsInMarket ? Number(compForm.yearsInMarket) : undefined,
            complianceCertifications: compForm.certsText
              .split(",")
              .map((s) => s.trim())
              .filter(Boolean),
            backingSummary: compForm.backingSummary,
            marketConnectionNotes: compForm.marketConnectionNotes,
            additionalContext: compForm.additionalContext,
            autoEvaluate: compForm.autoEvaluate,
          }),
        },
        orgId
      );
      setAddingCompany(false);
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function updateStage(company: CandidateCompany, stage: ProcurementStage, eligible: boolean) {
    await apiRequest(
      `/api/orgs/${orgId}/procurements/${procurementId}/companies/${company.id}/stage`,
      { method: "PATCH", body: JSON.stringify({ stage, eligibleForNextStep: eligible }) },
      orgId
    );
    await loadWorkspace();
  }

  async function triggerEvaluation(companyId: string) {
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/companies/${companyId}/evaluate`,
        {
          method: "POST",
          body: JSON.stringify({ teamTemplateId: runTeamChoice || "" }),
        },
        orgId
      );
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function saveMandateChanges(e: React.FormEvent) {
    e.preventDefault();
    if (!editingMandate) return;
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}`,
        { method: "PUT", body: JSON.stringify(editingMandate) },
        orgId
      );
      setEditingMandate(null);
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function uploadSingleFile(file: File, category: string, companyId = ""): Promise<ProcurementFile> {
    const fd = new FormData();
    fd.append("file", file);
    fd.append("category", category);
    if (companyId) fd.append("companyId", companyId);
    return apiRequest<ProcurementFile>(
      `/api/orgs/${orgId}/procurements/${procurementId}/files`,
      { method: "POST", body: fd },
      orgId
    );
  }

  async function handleAddNote(e: React.FormEvent) {
    e.preventDefault();
    if (!selectedCompanyId || !noteContent.trim()) return;
    setError("");
    try {
      const attachmentIds: string[] = [];
      if (noteFile) {
        const uploaded = await uploadSingleFile(noteFile, "NOTE_ATTACHMENT", selectedCompanyId);
        attachmentIds.push(uploaded.id);
      }
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/notes`,
        {
          method: "POST",
          body: JSON.stringify({
            companyId: selectedCompanyId,
            content: noteContent,
            attachmentFileIds: attachmentIds,
          }),
        },
        orgId
      );
      setNoteContent("");
      setNoteFile(null);
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function handleScheduleMeeting(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const start = new Date(mtgForm.startTime);
      const end = new Date(start.getTime() + 60 * 60 * 1000);
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/meetings`,
        {
          method: "POST",
          body: JSON.stringify({
            companyId: mtgForm.companyId || selectedCompanyId,
            title: mtgForm.title,
            agenda: mtgForm.agenda,
            meetingLink: mtgForm.meetingLink,
            location: mtgForm.location,
            startTime: start.toISOString(),
            endTime: end.toISOString(),
            attendees: mtgForm.attendeesText
              .split(",")
              .map((s) => s.trim())
              .filter(Boolean),
          }),
        },
        orgId
      );
      setMtgForm({ ...mtgForm, title: "", agenda: "" });
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function handleGeneralUpload(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0];
    if (!f) return;
    try {
      await uploadSingleFile(f, "BRIEF");
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function handleCreateShare(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/shares`,
        { method: "POST", body: JSON.stringify(shareForm) },
        orgId
      );
      setCreatingShare(false);
      setShareForm({ ...shareForm, password: "" });
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function revokeShare(id: string) {
    await apiRequest(`/api/orgs/${orgId}/procurements/${procurementId}/shares/${id}`, { method: "DELETE" }, orgId);
    await loadWorkspace();
  }

  async function openReportModal(fileId: string, fallbackName = "AI-Evaluation-Report.pdf") {
    const rec = files.find((f) => f.id === fileId);
    const fileName = rec?.fileName || fallbackName;
    const mimeType =
      rec?.mimeType || (fileName.toLowerCase().endsWith(".md") ? "text/markdown" : "application/pdf");
    const isText =
      mimeType.startsWith("text/") ||
      fileName.toLowerCase().endsWith(".md") ||
      fileName.toLowerCase().endsWith(".json");

    if (!isText) {
      setReportModal({ fileId, fileName, mimeType });
      return;
    }

    setReportModal({ fileId, fileName, mimeType, loading: true });
    try {
      const res = await fetch(`/api/orgs/${orgId}/files/${encodeURIComponent(fileId)}/download?inline=1`, {
        credentials: "include",
        headers: { "X-Org-Id": orgId },
      });
      if (!res.ok) throw new Error(`Unable to load preview (${res.status})`);
      const txt = await res.text();
      setReportModal({ fileId, fileName, mimeType, textContent: txt, loading: false });
    } catch (err: any) {
      setReportModal(null);
      setError(err.message || "Failed to load file preview");
    }
  }

  if (!proc) {
    return <div className="text-sm text-slate-400 p-6">Loading procurement command center...</div>;
  }

  const activeRunsCount = evaluations.filter((e) => e.status === "PENDING" || e.status === "IN_PROGRESS").length;
  const eligibleCount = companies.filter((c) => c.eligibleForNextStep).length;

  return (
    <div className="space-y-6">
      {/* Header Banner */}
      <div className="rounded-2xl bg-slate-900/80 border border-slate-800 p-6 space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="space-y-1">
            <button
              onClick={() => onNavigate("/procurements")}
              className="inline-flex items-center gap-1.5 text-xs text-slate-400 hover:text-white mb-1"
            >
              <ArrowLeft className="h-3.5 w-3.5" /> All Procurements
            </button>
            <div className="flex flex-wrap items-center gap-2.5">
              <span className="text-xs font-mono text-indigo-300 bg-indigo-500/15 border border-indigo-500/30 px-2.5 py-0.5 rounded-md">
                {proc.code}
              </span>
              <h1 className="text-2xl font-bold text-white tracking-tight">{proc.title}</h1>
              <span className="text-xs rounded-full bg-emerald-500/15 border border-emerald-500/30 px-2.5 py-0.5 text-emerald-300">
                {formatLabel.procurementStatus(proc.status)}
              </span>
            </div>
            <div className="text-xs text-slate-400">
              Client: <strong className="text-slate-200">{client?.name || proc.clientName}</strong> • Sector Rubric:{" "}
              <strong className="text-indigo-300">{proc.defaultSectorName || "General"}</strong> • Budget:{" "}
              <strong className="text-slate-200">{proc.budgetRangeUsd || "TBD"}</strong> •{" "}
              <strong className="text-emerald-300">{eligibleCount}</strong> company(s) eligible for next step
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {activeRunsCount > 0 && (
              <span className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-950 border border-indigo-700/60 px-3 py-1.5 text-xs text-indigo-200">
                <RefreshCw className="h-3.5 w-3.5 animate-spin" /> {activeRunsCount} AI team evaluation(s) running
              </span>
            )}
            {teamTemplates.length > 1 && can("eval:evaluation:run") && (
              <select
                value={runTeamChoice}
                onChange={(e) => setRunTeamChoice(e.target.value)}
                title="AI Team to use when clicking Run AI Team"
                className="rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-slate-200"
              >
                <option value="">AI Team: Auto (Sector Default / Conditional)</option>
                {teamTemplates.map((tt) => (
                  <option key={tt.id} value={tt.id}>
                    AI Team: {tt.name}
                  </option>
                ))}
              </select>
            )}
            {can("eval:procurement:update") && (
              <button
                type="button"
                onClick={() => setEditingMandate(JSON.parse(JSON.stringify(proc)))}
                className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 text-xs font-medium text-white"
              >
                <Settings2 className="h-3.5 w-3.5 text-indigo-300" /> Rules &amp; Audit Concerns
              </button>
            )}
            {can("eval:company:create") && (
              <button
                onClick={() => {
                  setCompForm({ ...compForm, sectorId: proc.defaultSectorId || sectors[0]?.id || "" });
                  setAddingCompany(true);
                }}
                className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-3.5 py-2 text-xs font-semibold text-white"
              >
                <Plus className="h-4 w-4" /> Add Candidate Company
              </button>
            )}
          </div>
        </div>

        {proc.clientExpectations && (
          <div className="rounded-xl bg-slate-950/70 border border-slate-800/80 p-3.5 text-xs text-slate-300 leading-relaxed">
            <span className="font-semibold text-indigo-300">Client Expectations & Needs: </span>
            {proc.clientExpectations}
          </div>
        )}

        {/* Sub-navigation Tabs */}
        <div className="flex flex-wrap gap-2.5 pt-4 border-t border-slate-800/80">
          {[
            { id: "pipeline", label: `Companies & Procurement Pipeline (${companies.length})` },
            { id: "evaluations", label: `AI Team Evaluation Runs (${evaluations.length})` },
            { id: "collaboration", label: `Progress Notes (${notes.length}) & Meetings (${meetings.length})` },
            { id: "sharing", label: `Files (${files.length}) & Client Share Links (${shareLinks.length})` },
          ].map((t) => (
            <button
              key={t.id}
              onClick={() => setTab(t.id as any)}
              className={`rounded-xl px-3.5 py-2 text-xs font-medium transition ${
                tab === t.id
                  ? "bg-indigo-600 text-white shadow-sm"
                  : "bg-slate-950/60 text-slate-400 hover:text-white border border-slate-800"
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      {error && <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">{error}</div>}

      {/* TAB 1: COMPANIES & PROCUREMENT PIPELINE */}
      {tab === "pipeline" && (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-5">
          {companies.map((c) => {
            const stgMeta = PROCUREMENT_STAGES.find((s) => s.key === c.stage) || PROCUREMENT_STAGES[0];
            const latestEval =
              evaluations.find((e) => e.id === c.latestEvaluationId) || evaluations.find((e) => e.companyId === c.id);
            const stdOut = c.latestOutput || latestEval?.standardizedOutput;
            const displayScore = stdOut?.total_score ?? c.latestScore;
            const displayStats =
              stdOut?.stats && stdOut.stats.length > 0
                ? stdOut.stats
                : [
                    { label: "Debt/Equity", stat: c.estimatedDebtToEquity !== undefined ? `${c.estimatedDebtToEquity}x` : "N/A" },
                    { label: "Runway", stat: c.estimatedRunwayMonths !== undefined ? `${c.estimatedRunwayMonths}mo` : "N/A" },
                    { label: "Tenure", stat: c.yearsInMarket !== undefined ? `${c.yearsInMarket}yr` : "N/A" },
                  ];
            const displayLabels =
              stdOut?.labels && stdOut.labels.length > 0 ? stdOut.labels : c.complianceCertifications || [];
            const displaySynopsis = stdOut?.synopsis || c.backingSummary || c.marketConnectionNotes;
            const companyDossierFile =
              (latestEval?.reportFileId && files.find((f) => f.id === latestEval.reportFileId)) ||
              files.find((f) => f.companyId === c.id && f.category === "EVALUATION_DOSSIER");
            const reportFileId = latestEval?.reportFileId || companyDossierFile?.id;

            return (
              <div key={c.id} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-5 flex flex-col justify-between space-y-4">
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <h3 className="text-base font-semibold text-white">{c.name}</h3>
                      <div className="text-xs text-slate-400">
                        {c.sectorName || "Sector"} • {c.country || "Global"} • {c.headcountRange || "N/A"} emp
                      </div>
                    </div>
                    {displayScore !== undefined && (
                      <div className="text-right shrink-0">
                        <div className="text-lg font-bold text-emerald-400">{displayScore}/100</div>
                        <div className="text-[11px] font-semibold text-slate-300">{formatLabel.verdict(c.latestVerdict)}</div>
                      </div>
                    )}
                  </div>

                  {/* Standardized Dynamic Stats */}
                  <div
                    className={`grid gap-2 text-[11px] ${
                      displayStats.length === 2 || displayStats.length === 4 ? "grid-cols-2" : "grid-cols-3"
                    }`}
                  >
                    {displayStats.map((st, idx) => (
                      <div key={`${st.label}-${idx}`} className="rounded-lg bg-slate-950/80 border border-slate-800 p-2 min-w-0">
                        <div className="text-slate-500 truncate" title={st.label}>
                          {st.label}
                        </div>
                        <div className="text-slate-200 font-semibold truncate" title={st.stat}>
                          {st.stat}
                        </div>
                      </div>
                    ))}
                  </div>

                  {displayLabels.length > 0 && (
                    <div className="flex flex-wrap gap-1.5">
                      {displayLabels.map((lbl, idx) => (
                        <span
                          key={`${lbl}-${idx}`}
                          className="text-[10px] rounded-md bg-indigo-950/80 border border-indigo-800/50 px-2 py-0.5 text-indigo-200"
                        >
                          {lbl}
                        </span>
                      ))}
                    </div>
                  )}

                  {displaySynopsis && (
                    <p className="text-xs text-slate-400 line-clamp-2 leading-relaxed">{displaySynopsis}</p>
                  )}
                </div>

                {/* Stage Progression & Actions */}
                <div className="pt-3 border-t border-slate-800/80 space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <select
                      disabled={!can("eval:company:advanceStage")}
                      value={c.stage}
                      onChange={(e) => updateStage(c, e.target.value as ProcurementStage, c.eligibleForNextStep)}
                      className={`rounded-lg border px-2.5 py-1 text-xs font-medium ${stgMeta.badgeClass}`}
                    >
                      {PROCUREMENT_STAGES.map((s) => (
                        <option key={s.key} value={s.key} className="bg-slate-900 text-white">
                          Stage: {s.label}
                        </option>
                      ))}
                    </select>

                    <label className="flex items-center gap-1.5 text-xs text-emerald-300 cursor-pointer">
                      <input
                        type="checkbox"
                        disabled={!can("eval:company:advanceStage")}
                        checked={c.eligibleForNextStep}
                        onChange={(e) => updateStage(c, c.stage, e.target.checked)}
                      />
                      Eligible Next Step
                    </label>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-2">
                    {can("eval:evaluation:run") && (
                      <button
                        onClick={() => triggerEvaluation(c.id)}
                        className="flex-1 inline-flex items-center justify-center gap-1.5 rounded-xl bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/40 px-3 py-1.5 text-xs font-medium text-indigo-200 transition whitespace-nowrap"
                      >
                        <Play className="h-3.5 w-3.5" />
                        {c.latestEvaluationStatus === "IN_PROGRESS" || c.latestEvaluationStatus === "PENDING"
                          ? `AI Team: ${formatLabel.evalStatus(c.latestEvaluationStatus)}`
                          : "Run AI Team"}
                      </button>
                    )}
                    {reportFileId && (
                      <button
                        type="button"
                        onClick={() =>
                          openReportModal(
                            reportFileId,
                            companyDossierFile?.fileName || `AI-Evaluation-Report-${c.name}.pdf`
                          )
                        }
                        className="inline-flex items-center gap-1 rounded-xl bg-emerald-600/20 hover:bg-emerald-600/30 border border-emerald-500/40 px-2.5 py-1.5 text-xs font-medium text-emerald-200 whitespace-nowrap"
                        title="Open PDF Evaluation Report in Modal"
                      >
                        <Eye className="h-3.5 w-3.5" /> PDF Report
                      </button>
                    )}
                    {latestEval && (
                      <button
                        onClick={() => {
                          setSelectedEval(latestEval);
                          setTab("evaluations");
                        }}
                        className="rounded-xl bg-slate-800 hover:bg-slate-700 px-2.5 py-1.5 text-xs text-slate-200"
                      >
                        Agents
                      </button>
                    )}
                    <button
                      onClick={() => {
                        setSelectedCompanyId(c.id);
                        setTab("collaboration");
                      }}
                      className="rounded-xl bg-slate-800 hover:bg-slate-700 px-2.5 py-1.5 text-xs text-slate-200"
                    >
                      Notes
                    </button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* TAB 2: AI TEAM EVALUATION RUNS INSPECTOR */}
      {tab === "evaluations" && (
        <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
          <div className="space-y-3">
            <h2 className="text-sm font-semibold text-white">Evaluation Queue & Run History</h2>
            {evaluations.map((ev) => (
              <button
                key={ev.id}
                onClick={() => setSelectedEval(ev)}
                className={`w-full text-left rounded-2xl border p-4 transition ${
                  selectedEval?.id === ev.id
                    ? "bg-indigo-950/50 border-indigo-500"
                    : "bg-slate-900/70 border-slate-800 hover:border-slate-700"
                }`}
              >
                <div className="flex items-center justify-between">
                  <span className="text-sm font-semibold text-white">{ev.companyName || ev.companyId}</span>
                  <span className="text-xs font-semibold text-emerald-300">
                    {ev.overallScore !== undefined ? `${ev.overallScore}/100 • ${formatLabel.verdict(ev.verdict)}` : formatLabel.evalStatus(ev.status)}
                  </span>
                </div>
                <div className="text-[11px] text-slate-400 mt-1">
                  Worker Pod: {ev.workerId || "Queued for next available worker pod..."} • {ev.teamPlan?.totalAgents || 4} bounded agents
                </div>
              </button>
            ))}
          </div>

          <div className="xl:col-span-2">
            {selectedEval || evaluations[0] ? (
              (() => {
                const ev = selectedEval || evaluations[0];
                return (
                  <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-5">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                      <div>
                        <div className="flex items-center gap-2">
                          <Cpu className="h-5 w-5 text-indigo-400" />
                          <h3 className="text-lg font-bold text-white">{ev.companyName} — AI Evaluation Team</h3>
                        </div>
                        <div className="text-xs text-slate-400 mt-1">
                          Team: <strong className="text-slate-200">{ev.teamPlan?.blueprintName || "Standard Evaluation Team"}</strong>
                          {ev.teamPlan?.workflowMode ? ` (${formatLabel.workflowMode(ev.teamPlan.workflowMode)})` : ""} •{" "}
                          {ev.debateRoundsExecuted ? `${ev.debateRoundsExecuted} round(s) • ` : ""}
                          Worker pod: <span className="font-mono text-indigo-300">{ev.workerId || "queued"}</span>
                        </div>
                        {ev.teamPlan?.teamSelectionReason && (
                          <div className="text-[11px] text-indigo-300 mt-0.5">{ev.teamPlan.teamSelectionReason}</div>
                        )}
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        {ev.overallScore !== undefined && (
                          <span className="rounded-xl bg-emerald-500/15 border border-emerald-500/30 px-3 py-1.5 text-sm font-bold text-emerald-300">
                            {ev.overallScore}/100 • {formatLabel.verdict(ev.verdict)}
                          </span>
                        )}
                        {ev.reportFileId && (
                          <>
                            <button
                              type="button"
                              onClick={() =>
                                openReportModal(
                                  ev.reportFileId!,
                                  `AI-Evaluation-Report-${ev.companyName || ev.companyId}.pdf`
                                )
                              }
                              className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-3 py-1.5 text-xs font-semibold text-white"
                            >
                              <Eye className="h-3.5 w-3.5" /> View PDF Report
                            </button>
                            <a
                              href={`/api/orgs/${orgId}/files/${ev.reportFileId}/download`}
                              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs font-medium text-white"
                            >
                              <Download className="h-3.5 w-3.5" /> Download PDF
                            </a>
                          </>
                        )}
                      </div>
                    </div>

                    {ev.standardizedOutput && (
                      <div className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 space-y-3">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="text-xs font-semibold text-indigo-300">
                            Standardized Final Output Card (Synced to Pipeline)
                          </div>
                          <button
                            type="button"
                            onClick={() => setShowStdJson((v) => !v)}
                            className="inline-flex items-center gap-1 text-[11px] text-slate-400 hover:text-white"
                          >
                            <Code2 className="h-3.5 w-3.5" /> {showStdJson ? "Hide JSON" : "View JSON"}
                          </button>
                        </div>
                        {ev.standardizedOutput.stats?.length > 0 && (
                          <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs">
                            <div className="rounded-lg bg-slate-900 border border-emerald-800/40 p-2.5">
                              <div className="text-[11px] text-slate-400">Total Score</div>
                              <div className="text-sm font-bold text-emerald-400">
                                {ev.standardizedOutput.total_score}/100
                              </div>
                            </div>
                            {ev.standardizedOutput.stats.map((st, idx) => (
                              <div key={idx} className="rounded-lg bg-slate-900 border border-slate-800 p-2.5">
                                <div className="text-[11px] text-slate-400 truncate">{st.label}</div>
                                <div className="text-sm font-semibold text-white truncate">{st.stat}</div>
                              </div>
                            ))}
                          </div>
                        )}
                        {ev.standardizedOutput.labels?.length > 0 && (
                          <div className="flex flex-wrap gap-1.5">
                            {ev.standardizedOutput.labels.map((lbl, idx) => (
                              <span
                                key={idx}
                                className="text-[10px] rounded-md bg-indigo-950 border border-indigo-800/60 px-2 py-0.5 text-indigo-200"
                              >
                                {lbl}
                              </span>
                            ))}
                          </div>
                        )}
                        {ev.standardizedOutput.synopsis && (
                          <p className="text-xs text-slate-300 leading-relaxed">{ev.standardizedOutput.synopsis}</p>
                        )}
                        {showStdJson && (
                          <pre className="rounded-lg bg-slate-900 border border-slate-800 p-3 text-[11px] font-mono text-emerald-300 overflow-x-auto">
                            {JSON.stringify(ev.standardizedOutput, null, 2)}
                          </pre>
                        )}
                      </div>
                    )}

                    {ev.executiveSummary && (
                      <div className="rounded-xl bg-indigo-950/40 border border-indigo-800/40 p-4 text-xs text-slate-200 leading-relaxed">
                        <strong className="text-indigo-300 block mb-1">Lead Synthesizer Executive Summary</strong>
                        {ev.executiveSummary}
                      </div>
                    )}

                    {ev.riskFlags?.length > 0 && (
                      <div className="rounded-xl bg-amber-950/40 border border-amber-800/40 p-4 space-y-1.5">
                        <div className="text-xs font-semibold text-amber-300 flex items-center gap-1.5">
                          <ShieldAlert className="h-4 w-4" /> Consolidated Risk Flags ({ev.riskFlags.length})
                        </div>
                        <ul className="list-disc list-inside text-xs text-amber-100/90 space-y-1">
                          {ev.riskFlags.map((rf, idx) => (
                            <li key={idx}>{rf}</li>
                          ))}
                        </ul>
                      </div>
                    )}

                    {/* Individual Specialist & Synthesizer Agent Cards */}
                    <div className="space-y-3">
                      <h4 className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                        Bounded Agent Execution Breakdown ({ev.agentRuns?.length || 0} Agents)
                      </h4>
                      {(ev.agentRuns || []).map((ar) => (
                        <div key={ar.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 space-y-2.5">
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex flex-wrap items-center gap-2">
                              {ar.archetype && (
                                <span
                                  className={`rounded border px-1.5 py-0.5 text-[10px] font-semibold ${
                                    ar.archetype === "DECISION_GATE"
                                      ? "bg-cyan-950 border-cyan-700/70 text-cyan-300"
                                      : ar.archetype === "COORDINATOR"
                                      ? "bg-emerald-950 border-emerald-800 text-emerald-300"
                                      : ar.archetype === "AUDITOR"
                                      ? "bg-amber-950 border-amber-800 text-amber-300"
                                      : "bg-indigo-950 border-indigo-800 text-indigo-300"
                                  }`}
                                >
                                  {formatLabel.archetype(ar.archetype)}
                                </span>
                              )}
                              <span className="text-sm font-semibold text-white">{ar.agentTitle}</span>
                              {(!ar.archetype || ar.archetype === "RESEARCHER") && (
                                <span className="text-[11px] rounded-md bg-slate-800 border border-slate-700 px-2 py-0.5 text-indigo-300">
                                  {formatLabel.dimension(ar.dimension)}
                                </span>
                              )}
                            </div>
                            <div className="flex items-center gap-2 text-xs">
                              <span className="text-slate-400 font-mono">{ar.modelUsed}</span>
                              {ar.score !== undefined && (
                                <span className="rounded-md bg-emerald-500/15 border border-emerald-500/30 px-2 py-0.5 font-semibold text-emerald-300">
                                  {ar.score}/100 ({formatLabel.verdict(ar.verdict)})
                                </span>
                              )}
                            </div>
                          </div>

                          <div className="flex flex-wrap gap-1">
                            {(ar.appliedRules || []).map((r, i) => (
                              <span key={`r-${i}`} className="text-[10px] rounded bg-slate-900 border border-slate-800 px-2 py-0.5 text-slate-400">
                                [{formatLabel.layer(r.layer)}] {r.title}
                              </span>
                            ))}
                            {(ar.appliedConcerns || []).map((c, i) => (
                              <span key={`c-${i}`} className="text-[10px] rounded bg-amber-950/60 border border-amber-800/60 px-2 py-0.5 text-amber-300">
                                [Concern • {formatLabel.layer(c.layer)}] {c.title}
                              </span>
                            ))}
                          </div>

                          {ar.reasoningText && (
                            <div className="text-[11px] italic text-slate-400 border-l-2 border-indigo-500/40 pl-3">
                              Reasoning: {ar.reasoningText}
                            </div>
                          )}

                          <pre className="whitespace-pre-wrap font-sans text-xs text-slate-200 leading-relaxed pt-1">
                            {ar.findingsMarkdown}
                          </pre>
                        </div>
                      ))}
                    </div>
                  </div>
                );
              })()
            ) : (
              <div className="rounded-2xl bg-slate-900/50 border border-slate-800 p-10 text-center text-sm text-slate-400">
                No AI team evaluations have run for this procurement yet.
              </div>
            )}
          </div>
        </div>
      )}

      {/* TAB 3: COMPANY PROGRESS NOTES, ATTACHMENTS & MEETINGS */}
      {tab === "collaboration" && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Progress Notes & File Attachments */}
          <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-base font-semibold text-white flex items-center gap-2">
                <MessageSquarePlus className="h-4 w-4 text-indigo-400" /> Company Progress Notes & Attachments
              </h2>
              <select
                value={selectedCompanyId}
                onChange={(e) => setSelectedCompanyId(e.target.value)}
                className="rounded-xl bg-slate-950 border border-slate-800 px-3 py-1.5 text-xs text-white"
              >
                {companies.map((c) => (
                  <option key={c.id} value={c.id}>{c.name}</option>
                ))}
              </select>
            </div>

            {can("eval:note:create") && selectedCompanyId && (
              <form onSubmit={handleAddNote} className="space-y-2.5">
                <textarea
                  required
                  rows={3}
                  value={noteContent}
                  onChange={(e) => setNoteContent(e.target.value)}
                  placeholder="Jot due-diligence notes, pricing concessions, legal feedback, or onboarding progress..."
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-xs text-white"
                />
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <label className="inline-flex items-center gap-1.5 text-xs text-slate-300 cursor-pointer bg-slate-950 border border-slate-800 rounded-xl px-3 py-1.5">
                    <Paperclip className="h-3.5 w-3.5 text-indigo-400" />
                    <span>{noteFile ? noteFile.name : "Attach Document"}</span>
                    <input type="file" className="hidden" onChange={(e) => setNoteFile(e.target.files?.[0] || null)} />
                  </label>
                  <button
                    type="submit"
                    className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-1.5 text-xs font-semibold text-white"
                  >
                    Post Progress Note
                  </button>
                </div>
              </form>
            )}

            <div className="space-y-3 pt-2">
              {notes
                .filter((n) => !selectedCompanyId || n.companyId === selectedCompanyId)
                .map((n) => (
                  <div key={n.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 space-y-2">
                    <div className="flex items-center justify-between text-xs">
                      <span className="font-semibold text-white">{n.authorName}</span>
                      <span className="text-slate-500">
                        {formatLabel.stage(n.stageAtNote)} • {new Date(n.createdAt).toLocaleString()}
                      </span>
                    </div>
                    <p className="text-xs text-slate-300 leading-relaxed whitespace-pre-wrap">{n.content}</p>
                    {(n.attachments || []).length > 0 && (
                      <div className="flex flex-wrap gap-2 pt-1">
                        {n.attachments!.map((att) => (
                          <a
                            key={att.id}
                            href={`/api/orgs/${orgId}/files/${att.id}/download`}
                            className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-950/70 border border-indigo-800/50 px-2.5 py-1 text-[11px] text-indigo-200 hover:bg-indigo-900/60"
                          >
                            <FileText className="h-3 w-3" /> {att.fileName}
                          </a>
                        ))}
                      </div>
                    )}
                  </div>
                ))}
            </div>
          </div>

          {/* Scheduled Procurement Meetings */}
          <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
            <h2 className="text-base font-semibold text-white flex items-center gap-2">
              <CalendarClock className="h-4 w-4 text-emerald-400" /> Schedule & Track Vendor Meetings
            </h2>

            {can("eval:meeting:manage") && (
              <form onSubmit={handleScheduleMeeting} className="rounded-xl bg-slate-950/70 border border-slate-800 p-4 space-y-3">
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <input
                    required
                    placeholder="Meeting title (e.g. Security Deep Dive)"
                    value={mtgForm.title}
                    onChange={(e) => setMtgForm({ ...mtgForm, title: e.target.value })}
                    className="rounded-lg bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs text-white"
                  />
                  <select
                    value={mtgForm.companyId || selectedCompanyId}
                    onChange={(e) => setMtgForm({ ...mtgForm, companyId: e.target.value })}
                    className="rounded-lg bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs text-white"
                  >
                    <option value="">General Client Sync</option>
                    {companies.map((c) => (
                      <option key={c.id} value={c.id}>{c.name}</option>
                    ))}
                  </select>
                  <input
                    type="datetime-local"
                    required
                    value={mtgForm.startTime}
                    onChange={(e) => setMtgForm({ ...mtgForm, startTime: e.target.value })}
                    className="rounded-lg bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs text-white"
                  />
                  <input
                    placeholder="Meeting URL or Location"
                    value={mtgForm.meetingLink}
                    onChange={(e) => setMtgForm({ ...mtgForm, meetingLink: e.target.value })}
                    className="rounded-lg bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs text-white"
                  />
                </div>
                <input
                  placeholder="Attendees (comma-separated emails)"
                  value={mtgForm.attendeesText}
                  onChange={(e) => setMtgForm({ ...mtgForm, attendeesText: e.target.value })}
                  className="w-full rounded-lg bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs text-white"
                />
                <textarea
                  rows={2}
                  placeholder="Agenda & procurement objectives..."
                  value={mtgForm.agenda}
                  onChange={(e) => setMtgForm({ ...mtgForm, agenda: e.target.value })}
                  className="w-full rounded-lg bg-slate-900 border border-slate-800 px-3 py-1.5 text-xs text-white"
                />
                <div className="flex justify-end">
                  <button type="submit" className="rounded-xl bg-emerald-600 hover:bg-emerald-500 px-4 py-1.5 text-xs font-semibold text-white">
                    Schedule Meeting
                  </button>
                </div>
              </form>
            )}

            <div className="space-y-2.5">
              {meetings.map((m) => (
                <div key={m.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 space-y-1.5">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm font-semibold text-white">{m.title}</span>
                    {m.companyName && (
                      <span className="text-[10px] rounded bg-indigo-500/15 border border-indigo-500/30 px-2 py-0.5 text-indigo-300">
                        {m.companyName}
                      </span>
                    )}
                  </div>
                  <div className="text-xs text-slate-400">
                    {new Date(m.startTime).toLocaleString()} • {m.location}
                  </div>
                  {m.agenda && <p className="text-xs text-slate-300">{m.agenda}</p>}
                  {m.meetingLink && (
                    <a
                      href={m.meetingLink}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1 text-xs text-indigo-400 hover:text-indigo-300"
                    >
                      Join Meeting <ExternalLink className="h-3 w-3" />
                    </a>
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* TAB 4: PROCUREMENT FILES & PASSWORD-PROTECTED CLIENT SHARE LINKS */}
      {tab === "sharing" && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Files Repository */}
          <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-5">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div className="min-w-0 flex-1 space-y-1">
                <h2 className="text-base font-semibold text-white">Procurement Files & AI Evaluation Dossiers</h2>
                <p className="text-xs text-slate-400 leading-relaxed">
                  Includes RFP briefs, compliance artifacts, and worker-generated AI dossiers.
                </p>
              </div>
              {can("eval:file:upload") && (
                <label className="shrink-0 whitespace-nowrap inline-flex items-center gap-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-4 py-2 text-xs font-semibold text-white cursor-pointer transition">
                  <Upload className="h-3.5 w-3.5 text-indigo-300" /> Upload File
                  <input type="file" className="hidden" onChange={handleGeneralUpload} />
                </label>
              )}
            </div>

            <div className="space-y-2.5">
              {files.map((f) => {
                const canPreview =
                  f.mimeType === "application/pdf" ||
                  f.fileName.toLowerCase().endsWith(".pdf") ||
                  f.mimeType.startsWith("text/") ||
                  f.fileName.toLowerCase().endsWith(".md") ||
                  f.fileName.toLowerCase().endsWith(".json");
                return (
                  <div key={f.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5 flex items-center justify-between gap-3">
                    <div className="min-w-0">
                      <div className="text-xs font-semibold text-white truncate">{f.fileName}</div>
                      <div className="text-[11px] text-slate-400">
                        {formatLabel.fileCategory(f.category)} • {(f.sizeBytes / 1024).toFixed(1)} KB • Uploaded by {f.uploadedBy}
                      </div>
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      {canPreview && (
                        <button
                          type="button"
                          onClick={() => openReportModal(f.id, f.fileName)}
                          className="whitespace-nowrap inline-flex items-center gap-1.5 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/40 px-3 py-1.5 text-xs font-medium text-indigo-200 transition"
                        >
                          <Eye className="h-3.5 w-3.5" /> View
                        </button>
                      )}
                      <a
                        href={`/api/orgs/${orgId}/files/${f.id}/download`}
                        className="whitespace-nowrap inline-flex items-center gap-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-700/80 px-3 py-1.5 text-xs font-medium text-indigo-300 transition"
                      >
                        <Download className="h-3.5 w-3.5" /> Download
                      </a>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>

          {/* Password-Protected External Client Share Links */}
          <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-5">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div className="min-w-0 flex-1 space-y-1">
                <h2 className="text-base font-semibold text-white flex items-center gap-2">
                  <Link2 className="h-4 w-4 text-emerald-400 shrink-0" />
                  <span>Password-Protected Client Portal Links</span>
                </h2>
                <p className="text-xs text-slate-400 leading-relaxed">
                  Issue external links for clients to enter a password and view procurement files & shortlisted scores.
                </p>
              </div>
              {can("eval:share:manage") && (
                <button
                  onClick={() => setCreatingShare(true)}
                  className="shrink-0 whitespace-nowrap inline-flex items-center gap-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-4 py-2 text-xs font-semibold text-white shadow-sm shadow-emerald-600/20 transition"
                >
                  <Plus className="h-3.5 w-3.5" /> Create Share Link
                </button>
              )}
            </div>

            <div className="space-y-3">
              {shareLinks.map((sl) => {
                const fullUrl = `${clientPortalUrl}/s/${sl.token}`;
                return (
                  <div key={sl.id} className="rounded-xl bg-slate-950/80 border border-slate-800 p-4 space-y-3">
                    <div className="flex items-center justify-between gap-3">
                      <span className="text-sm font-semibold text-white">{sl.label}</span>
                      <span
                        className={`shrink-0 whitespace-nowrap text-[10px] rounded-full px-2.5 py-0.5 border ${
                          sl.revoked
                            ? "bg-rose-950 border-rose-800 text-rose-300"
                            : "bg-emerald-950 border-emerald-800 text-emerald-300"
                        }`}
                      >
                        {sl.revoked ? "Revoked" : `Active • ${sl.accessCount} views`}
                      </span>
                    </div>
                    <div className="text-xs font-mono text-indigo-300 bg-slate-900 border border-slate-800 rounded-lg px-3 py-2 truncate">
                      {fullUrl}
                    </div>
                    <div className="flex flex-wrap items-center justify-between gap-3 text-[11px] text-slate-400">
                      <span>
                        Downloads: {sl.allowDownload ? "Allowed" : "View-only"} • Scores:{" "}
                        {sl.includeCompanyScores ? "Included" : "Hidden"}
                      </span>
                      <div className="flex items-center gap-3 shrink-0">
                        <button
                          onClick={() => {
                            navigator.clipboard?.writeText(fullUrl);
                            setCopiedToken(sl.token);
                            setTimeout(() => setCopiedToken(""), 2000);
                          }}
                          className="whitespace-nowrap inline-flex items-center gap-1 text-indigo-400 hover:text-indigo-300 font-medium"
                        >
                          {copiedToken === sl.token ? <CheckCircle2 className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                          {copiedToken === sl.token ? "Copied" : "Copy Link"}
                        </button>
                        <a
                          href={fullUrl}
                          target="_blank"
                          rel="noreferrer"
                          className="whitespace-nowrap inline-flex items-center gap-1 text-emerald-400 hover:text-emerald-300 font-medium"
                        >
                          Open Portal <ExternalLink className="h-3 w-3" />
                        </a>
                        {!sl.revoked && can("eval:share:manage") && (
                          <button onClick={() => revokeShare(sl.id)} className="text-rose-400 hover:text-rose-300 ml-1">
                            <Trash2 className="h-3.5 w-3.5" />
                          </button>
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      )}

      {/* Add Candidate Company Modal */}
      {addingCompany && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form onSubmit={handleAddCompany} className="w-full max-w-xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[90vh] overflow-y-auto">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">Add Candidate Company to Evaluate</h3>
              <button type="button" onClick={() => setAddingCompany(false)}><X className="h-4 w-4 text-slate-400" /></button>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Company Name *</label>
                <input
                  required
                  value={compForm.name}
                  onChange={(e) => setCompForm({ ...compForm, name: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Sector Rubric</label>
                <select
                  value={compForm.sectorId}
                  onChange={(e) => setCompForm({ ...compForm, sectorId: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                >
                  {sectors.map((s) => (
                    <option key={s.id} value={s.id}>{s.name}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Website</label>
                <input
                  value={compForm.website}
                  onChange={(e) => setCompForm({ ...compForm, website: e.target.value })}
                  placeholder="https://vendor.io"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Country / Jurisdiction</label>
                <input
                  value={compForm.country}
                  onChange={(e) => setCompForm({ ...compForm, country: e.target.value })}
                  placeholder="United States / Germany"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
            </div>

            <div className="grid grid-cols-3 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Est. Debt-to-Equity</label>
                <input
                  type="number"
                  step="0.05"
                  value={compForm.estimatedDebtToEquity}
                  onChange={(e) => setCompForm({ ...compForm, estimatedDebtToEquity: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Runway (Months)</label>
                <input
                  type="number"
                  value={compForm.estimatedRunwayMonths}
                  onChange={(e) => setCompForm({ ...compForm, estimatedRunwayMonths: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Years in Market</label>
                <input
                  type="number"
                  value={compForm.yearsInMarket}
                  onChange={(e) => setCompForm({ ...compForm, yearsInMarket: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Compliance Certifications (comma-separated)</label>
              <input
                value={compForm.certsText}
                onChange={(e) => setCompForm({ ...compForm, certsText: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Financial Backing & Investors</label>
              <input
                value={compForm.backingSummary}
                onChange={(e) => setCompForm({ ...compForm, backingSummary: e.target.value })}
                placeholder="Series B ($45M) led by Institutional Partners..."
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Market Connections & Reference Notes</label>
              <textarea
                rows={2}
                value={compForm.marketConnectionNotes}
                onChange={(e) => setCompForm({ ...compForm, marketConnectionNotes: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>

            <label className="flex items-center gap-2 text-xs text-indigo-300 cursor-pointer">
              <input
                type="checkbox"
                checked={compForm.autoEvaluate}
                onChange={(e) => setCompForm({ ...compForm, autoEvaluate: e.target.checked })}
              />
              Immediately queue AI Evaluation Team run for worker pods
            </label>

            <div className="flex justify-end gap-2 pt-2">
              <button type="button" onClick={() => setAddingCompany(false)} className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300">Cancel</button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">Add Company</button>
            </div>
          </form>
        </div>
      )}

      {/* Create Password-Protected Share Link Modal */}
      {creatingShare && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form onSubmit={handleCreateShare} className="w-full max-w-md rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">Create Password-Protected Client Link</h3>
              <button type="button" onClick={() => setCreatingShare(false)}><X className="h-4 w-4 text-slate-400" /></button>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Data Room Label *</label>
              <input
                required
                value={shareForm.label}
                onChange={(e) => setShareForm({ ...shareForm, label: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Access Password (min 6 chars) *</label>
              <input
                required
                minLength={6}
                type="password"
                value={shareForm.password}
                onChange={(e) => setShareForm({ ...shareForm, password: e.target.value })}
                placeholder="Client access password"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Expires In (Days)</label>
              <input
                type="number"
                value={shareForm.expiresInDays}
                onChange={(e) => setShareForm({ ...shareForm, expiresInDays: Number(e.target.value) })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <label className="flex items-center gap-2 text-xs text-slate-200">
              <input
                type="checkbox"
                checked={shareForm.allowDownload}
                onChange={(e) => setShareForm({ ...shareForm, allowDownload: e.target.checked })}
              />
              Allow client to download procurement files & AI evaluation dossiers
            </label>
            <label className="flex items-center gap-2 text-xs text-slate-200">
              <input
                type="checkbox"
                checked={shareForm.includeCompanyScores}
                onChange={(e) => setShareForm({ ...shareForm, includeCompanyScores: e.target.checked })}
              />
              Display candidate company stage & AI scorecard summary
            </label>
            <div className="flex justify-end gap-2 pt-2">
              <button type="button" onClick={() => setCreatingShare(false)} className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300">Cancel</button>
              <button type="submit" className="rounded-xl bg-emerald-600 px-4 py-2 text-xs font-semibold text-white">Generate Link</button>
            </div>
          </form>
        </div>
      )}

      {/* Layer 4 Procurement Rules, Audit Concerns & AI Team Selection Modal */}
      {editingMandate && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveMandateChanges}
            className="w-full max-w-2xl rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[92vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                Procurement Rules, Audit Concerns &amp; AI Team
              </h3>
              <button type="button" onClick={() => setEditingMandate(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Client Expectations &amp; Context</label>
              <textarea
                rows={2}
                value={editingMandate.clientExpectations || ""}
                onChange={(e) => setEditingMandate({ ...editingMandate, clientExpectations: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Pinned AI Evaluation Team (Optional)</label>
              <select
                value={editingMandate.teamTemplateId || ""}
                onChange={(e) => setEditingMandate({ ...editingMandate, teamTemplateId: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              >
                <option value="">Auto-Select via Sector &amp; Conditional Bindings</option>
                {teamTemplates.map((tt) => (
                  <option key={tt.id} value={tt.id}>
                    {tt.name}
                  </option>
                ))}
              </select>
            </div>

            {/* Per-Procurement Agent Model Overrides (Cost & Thinking Optimization) */}
            {models.length > 0 && (
              <div className="pt-2 border-t border-slate-800 space-y-2">
                <div>
                  <span className="text-xs font-semibold text-cyan-300">
                    Per-Agent Model Overrides (Thinking &amp; Cost Optimization)
                  </span>
                  <p className="text-[11px] text-slate-400">
                    Optionally override specific agent slots for this procurement (e.g. Jev System-1 probability gatekeeper or deep-thinking auditor).
                  </p>
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                  {(() => {
                    const activeTeam =
                      teamTemplates.find((t) => t.id === editingMandate.teamTemplateId) ||
                      teamTemplates.find((t) => t.isDefault) ||
                      teamTemplates[0];
                    const slots = activeTeam?.slots?.filter((s) => s.enabled) || [
                      { slotKey: "jev_probability_gate", titleOverride: "System-1 Probability Gate" },
                      { slotKey: "compliance_security", titleOverride: "Security & Compliance Researcher" },
                      { slotKey: "financial_health", titleOverride: "Financial Health Researcher" },
                      { slotKey: "market_backing", titleOverride: "Market & Technical Researcher" },
                      { slotKey: "red_team_auditor", titleOverride: "Red-Team Auditor" },
                      { slotKey: "lead_synthesizer", titleOverride: "Lead Coordinator" },
                    ];
                    return slots.map((s) => (
                      <div key={s.slotKey} className="rounded-xl bg-slate-950 border border-slate-800 p-2.5">
                        <label className="block text-[11px] font-medium text-slate-300 mb-1 truncate">
                          {s.titleOverride || formatLabel.dimension(s.slotKey)}
                        </label>
                        <select
                          value={editingMandate.slotModelOverrides?.[s.slotKey] || ""}
                          onChange={(e) => {
                            const nextMap = { ...(editingMandate.slotModelOverrides || {}) };
                            if (e.target.value) {
                              nextMap[s.slotKey] = e.target.value;
                            } else {
                              delete nextMap[s.slotKey];
                            }
                            setEditingMandate({ ...editingMandate, slotModelOverrides: nextMap });
                          }}
                          className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2 py-1 text-xs text-white"
                        >
                          <option value="">Inherit Team / Role Default</option>
                          {models.map((m) => (
                            <option key={m.id} value={m.id}>
                              {m.name} ({formatLabel.costTier(m.costTier)})
                            </option>
                          ))}
                        </select>
                      </div>
                    ));
                  })()}
                </div>
              </div>
            )}

            {/* Layer 4 Procurement Rules (Researchers) */}
            <div className="pt-2 border-t border-slate-800 space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-indigo-300">
                  Layer 4 — Procurement Evaluation Rules (Researchers)
                </span>
                <button
                  type="button"
                  onClick={() =>
                    setEditingMandate({
                      ...editingMandate,
                      rules: [
                        ...(editingMandate.rules || []),
                        { dimension: "compliance_security", title: "", instruction: "", priority: "MUST_HAVE" },
                      ],
                    })
                  }
                  className="text-xs text-indigo-400 hover:text-indigo-300 font-medium"
                >
                  + Add Rule
                </button>
              </div>
              {(editingMandate.rules || []).map((r, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950 border border-slate-800 p-3 space-y-2">
                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <input
                      required
                      placeholder="Rule title"
                      value={r.title}
                      onChange={(e) => {
                        const next = [...(editingMandate.rules || [])];
                        next[idx] = { ...r, title: e.target.value };
                        setEditingMandate({ ...editingMandate, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={r.dimension}
                      onChange={(e) => {
                        const next = [...(editingMandate.rules || [])];
                        next[idx] = { ...r, dimension: e.target.value };
                        setEditingMandate({ ...editingMandate, rules: next });
                      }}
                      className="rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    >
                      <option value="all">{formatLabel.dimension("all")}</option>
                      {CORE_RULE_DOMAINS.map((d) => (
                        <option key={d.key} value={d.key}>
                          {d.label}
                        </option>
                      ))}
                    </select>
                    <div className="flex items-center gap-2">
                      <select
                        value={r.priority}
                        onChange={(e) => {
                          const next = [...(editingMandate.rules || [])];
                          next[idx] = { ...r, priority: e.target.value as any };
                          setEditingMandate({ ...editingMandate, rules: next });
                        }}
                        className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                      >
                        <option value="DEALBREAKER">Dealbreaker</option>
                        <option value="MUST_HAVE">Must-Have</option>
                        <option value="NICE_TO_HAVE">Nice-to-Have</option>
                      </select>
                      <button
                        type="button"
                        onClick={() =>
                          setEditingMandate({
                            ...editingMandate,
                            rules: (editingMandate.rules || []).filter((_, i) => i !== idx),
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
                    placeholder="Rule instruction..."
                    value={r.instruction}
                    onChange={(e) => {
                      const next = [...(editingMandate.rules || [])];
                      next[idx] = { ...r, instruction: e.target.value };
                      setEditingMandate({ ...editingMandate, rules: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>

            {/* Layer 4 Procurement Audit Concerns (Red-Team Auditor) */}
            <div className="pt-2 border-t border-slate-800 space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-amber-300">
                  Layer 4 — Procurement Audit Concerns (Red-Team Auditor)
                </span>
                <button
                  type="button"
                  onClick={() =>
                    setEditingMandate({
                      ...editingMandate,
                      auditConcerns: [
                        ...(editingMandate.auditConcerns || []),
                        { title: "", concern: "", severity: "HIGH", enabled: true },
                      ],
                    })
                  }
                  className="text-xs text-amber-400 hover:text-amber-300 font-medium"
                >
                  + Add Audit Concern
                </button>
              </div>
              {(editingMandate.auditConcerns || []).map((ac, idx) => (
                <div key={idx} className="rounded-xl bg-slate-950 border border-slate-800 p-3 space-y-2">
                  <div className="flex items-center gap-2">
                    <input
                      required
                      placeholder="Audit concern title"
                      value={ac.title}
                      onChange={(e) => {
                        const next = [...(editingMandate.auditConcerns || [])];
                        next[idx] = { ...ac, title: e.target.value };
                        setEditingMandate({ ...editingMandate, auditConcerns: next });
                      }}
                      className="flex-1 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                    />
                    <select
                      value={ac.severity || "HIGH"}
                      onChange={(e) => {
                        const next = [...(editingMandate.auditConcerns || [])];
                        next[idx] = { ...ac, severity: e.target.value };
                        setEditingMandate({ ...editingMandate, auditConcerns: next });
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
                        setEditingMandate({
                          ...editingMandate,
                          auditConcerns: (editingMandate.auditConcerns || []).filter((_, i) => i !== idx),
                        })
                      }
                      className="text-rose-400"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <input
                    required
                    placeholder="Specific risk or client worry the Auditor must probe..."
                    value={ac.concern}
                    onChange={(e) => {
                      const next = [...(editingMandate.auditConcerns || [])];
                      next[idx] = { ...ac, concern: e.target.value };
                      setEditingMandate({ ...editingMandate, auditConcerns: next });
                    }}
                    className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                </div>
              ))}
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditingMandate(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Procurement Mandate
              </button>
            </div>
          </form>
        </div>
      )}

      {/* In-App PDF & Dossier Report Viewer Modal */}
      {reportModal && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="w-full max-w-5xl h-[88vh] rounded-2xl bg-slate-900 border border-slate-800 p-5 flex flex-col gap-4 shadow-2xl">
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-800 pb-3">
              <div className="min-w-0">
                <h3 className="text-sm font-semibold text-white truncate">{reportModal.fileName}</h3>
                <div className="text-[11px] text-slate-400">
                  {reportModal.mimeType === "application/pdf" || reportModal.fileName.toLowerCase().endsWith(".pdf")
                    ? "AI Evaluation PDF Report"
                    : "Procurement Document Preview"}
                </div>
              </div>
              <div className="flex items-center gap-2 shrink-0">
                <a
                  href={`/api/orgs/${orgId}/files/${encodeURIComponent(reportModal.fileId)}/download?inline=1`}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs text-slate-200"
                >
                  <ExternalLink className="h-3.5 w-3.5" /> Open Tab
                </a>
                <a
                  href={`/api/orgs/${orgId}/files/${encodeURIComponent(reportModal.fileId)}/download`}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-white"
                >
                  <Download className="h-3.5 w-3.5" /> Download
                </a>
                <button
                  type="button"
                  onClick={() => setReportModal(null)}
                  className="rounded-xl bg-slate-800 hover:bg-slate-700 p-1.5 text-slate-300"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            </div>

            {reportModal.loading ? (
              <div className="flex-1 flex items-center justify-center text-xs text-slate-400">
                Loading report preview...
              </div>
            ) : reportModal.textContent !== undefined ? (
              <pre className="flex-1 overflow-y-auto whitespace-pre-wrap font-sans text-xs text-slate-200 leading-relaxed bg-slate-950/90 rounded-xl p-4 border border-slate-800">
                {reportModal.textContent}
              </pre>
            ) : (
              <iframe
                src={`/api/orgs/${orgId}/files/${encodeURIComponent(reportModal.fileId)}/download?inline=1`}
                title={reportModal.fileName}
                className="w-full flex-1 rounded-xl border border-slate-800 bg-white"
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
}
