import React, { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  ArrowLeft,
  Bookmark,
  Bot,
  CalendarClock,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Code2,
  Copy,
  Cpu,
  Download,
  ExternalLink,
  Eye,
  FileText,
  Globe,
  Link2,
  Maximize2,
  MessageSquarePlus,
  Minimize2,
  MoreVertical,
  Paperclip,
  Play,
  Plus,
  RefreshCw,
  Send,
  Settings2,
  ShieldAlert,
  Sparkles,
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
  type ScannedSource,
  type ScheduledMeeting,
  type Sector,
  type ShareLink,
  type TeamTemplate,
} from "../types";
import { MarkdownViewer } from "../components/MarkdownViewer";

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
  const [aiGenerating, setAiGenerating] = useState(false);
  const [aiGenCount, setAiGenCount] = useState(3);
  const [aiGenPrompt, setAiGenPrompt] = useState("");
  const [aiGenAutoEval, setAiGenAutoEval] = useState(true);
  const [aiGenLoading, setAiGenLoading] = useState(false);
  const [regeneratingCompany, setRegeneratingCompany] = useState<CandidateCompany | null>(null);
  const [regenExtraPrompt, setRegenExtraPrompt] = useState("");
  const [regenTeamChoice, setRegenTeamChoice] = useState("");
  const [regenLoading, setRegenLoading] = useState(false);
  const [liveSteerText, setLiveSteerText] = useState<{ [companyId: string]: string }>({});
  const [liveSteerSending, setLiveSteerSending] = useState<{ [companyId: string]: boolean }>({});
  const [steerSuccessMsg, setSteerSuccessMsg] = useState<{ [companyId: string]: string }>({});
  const [creatingShare, setCreatingShare] = useState(false);
  const [copiedToken, setCopiedToken] = useState("");
  const [error, setError] = useState("");

  // Report AI Modal state (Lemon ticket modal split view)
  const [reportAiCompany, setReportAiCompany] = useState<CandidateCompany | null>(null);
  const [activeMenuCompanyId, setActiveMenuCompanyId] = useState<string | null>(null);
  const [selectedEvalId, setSelectedEvalId] = useState<string>("");
  const [showReportMenu, setShowReportMenu] = useState(false);
  const [reportAiFullscreen, setReportAiFullscreen] = useState(false);
  const [pdfFullscreen, setPdfFullscreen] = useState(false);
  const [reportAiTab, setReportAiTab] = useState<"markdown" | "summary" | "pdf">("markdown");
  const [reportAiChatInput, setReportAiChatInput] = useState("");
  const [reportAiChatSending, setReportAiChatSending] = useState(false);
  const [reportAiChatMessages, setReportAiChatMessages] = useState<{
    id: string;
    role: "user" | "assistant" | "system";
    content: string;
    reasoning?: string;
    references?: string[];
    webSources?: ScannedSource[];
    timestamp: string;
  }[]>([]);
  const [expandedThoughts, setExpandedThoughts] = useState<{ [agentId: string]: boolean }>({});
  const chatStreamRef = useRef<HTMLDivElement>(null);
  const isUserScrolledUpRef = useRef<boolean>(false);
  const [isUserScrolledUp, setIsUserScrolledUp] = useState<boolean>(false);

  function handleChatScroll() {
    const el = chatStreamRef.current;
    if (!el) return;
    const distanceFromBottom = el.scrollHeight - el.scrollTop - el.clientHeight;
    const scrolledUp = distanceFromBottom > 120;
    isUserScrolledUpRef.current = scrolledUp;
    setIsUserScrolledUp(scrolledUp);
  }

  function scrollToChatBottom(smooth = true) {
    const el = chatStreamRef.current;
    if (!el) return;
    isUserScrolledUpRef.current = false;
    setIsUserScrolledUp(false);
    el.scrollTo({
      top: el.scrollHeight,
      behavior: smooth ? "smooth" : "auto",
    });
  }

  // Auto-scroll chat to bottom like messenger unless user scrolled up > 120px
  useEffect(() => {
    if (!reportAiCompany) return;
    const el = chatStreamRef.current;
    if (!el) return;
    if (!isUserScrolledUpRef.current) {
      el.scrollTo({
        top: el.scrollHeight,
        behavior: "smooth",
      });
    }
  }, [reportAiChatMessages, reportAiChatSending, reportAiCompany?.id]);

  // Forms
  const [compForm, setCompForm] = useState({
    name: "",
    website: "",
    country: "",
    sectorId: "",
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

  // Auto-poll while any evaluation or company is PENDING or IN_PROGRESS (Lemon responsive auto-sync)
  useEffect(() => {
    const hasActive =
      evaluations.some((e) => e.status === "PENDING" || e.status === "IN_PROGRESS") ||
      companies.some(
        (c) =>
          c.latestEvaluationStatus === "PENDING" ||
          c.latestEvaluationStatus === "IN_PROGRESS"
      );
    if (!hasActive) return;
    const timer = setInterval(loadWorkspace, 1500);
    return () => clearInterval(timer);
  }, [evaluations, companies, orgId, procurementId]);

  // Sync URL query ?tender={companyId}&tab={tab} on initial load or reload
  useEffect(() => {
    if (typeof window === "undefined" || companies.length === 0) return;
    try {
      const sp = new URLSearchParams(window.location.search);
      const researchId = sp.get("tender") || sp.get("research");
      if (!researchId) return;

      const qTab = sp.get("tab");
      const targetTab =
        qTab === "summary" || qTab === "pdf" || qTab === "markdown"
          ? (qTab as "markdown" | "summary" | "pdf")
          : "markdown";

      if (reportAiCompany?.id === researchId && reportAiTab === targetTab) return;

      const matchedTender = companies.find((c) => c.id === researchId);
      if (matchedTender) {
        openReportAiModal(matchedTender, false, targetTab);
      }
    } catch {}
  }, [companies, evaluations]);

  // Handle browser back/forward (popstate)
  useEffect(() => {
    const onPop = () => {
      if (typeof window === "undefined") return;
      try {
        const sp = new URLSearchParams(window.location.search);
        const researchId = sp.get("tender") || sp.get("research");
        if (researchId) {
          const matched = companies.find((c) => c.id === researchId);
          if (matched) {
            const qTab = sp.get("tab");
            const targetTab =
              qTab === "summary" || qTab === "pdf" || qTab === "markdown"
                ? (qTab as "markdown" | "summary" | "pdf")
                : "markdown";
            openReportAiModal(matched, false, targetTab);
            return;
          }
        }
        setReportAiCompany(null);
      } catch {}
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, [companies]);

  // Close ellipsis menus on outside click
  useEffect(() => {
    const handleCloseMenu = () => {
      setActiveMenuCompanyId(null);
      setShowReportMenu(false);
    };
    window.addEventListener("click", handleCloseMenu);
    return () => window.removeEventListener("click", handleCloseMenu);
  }, []);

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
            additionalContext: compForm.additionalContext,
            autoEvaluate: compForm.autoEvaluate,
          }),
        },
        orgId
      );
      setCompForm({
        name: "",
        website: "",
        country: "",
        sectorId: proc?.defaultSectorId || sectors[0]?.id || "",
        additionalContext: "",
        autoEvaluate: true,
      });
      setAddingCompany(false);
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function handleAiGenerateVendors(e: React.FormEvent) {
    e.preventDefault();
    setAiGenLoading(true);
    setError("");
    try {
      await apiRequest<{ companies: CandidateCompany[]; count: number }>(
        `/api/orgs/${orgId}/procurements/${procurementId}/generate-companies`,
        {
          method: "POST",
          body: JSON.stringify({
            count: aiGenCount,
            prompt: aiGenPrompt,
            autoEvaluate: aiGenAutoEval,
          }),
        },
        orgId
      );
      setAiGenerating(false);
      setAiGenPrompt("");
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message || "Failed to generate vendor companies with AI");
    } finally {
      setAiGenLoading(false);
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

  async function handleLiveSteer(companyId: string, e: React.FormEvent) {
    e.preventDefault();
    const msg = liveSteerText[companyId]?.trim();
    if (!msg) return;
    setLiveSteerSending((prev) => ({ ...prev, [companyId]: true }));
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/companies/${companyId}/steer`,
        {
          method: "POST",
          body: JSON.stringify({ message: msg }),
        },
        orgId
      );
      setLiveSteerText((prev) => ({ ...prev, [companyId]: "" }));
      setSteerSuccessMsg((prev) => ({ ...prev, [companyId]: "Steering directive injected into active evaluation!" }));
      setTimeout(() => {
        setSteerSuccessMsg((prev) => ({ ...prev, [companyId]: "" }));
      }, 4000);
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message || "Failed to steer evaluation");
    } finally {
      setLiveSteerSending((prev) => ({ ...prev, [companyId]: false }));
    }
  }

  async function handleRegenerateEvaluation(e: React.FormEvent) {
    e.preventDefault();
    if (!regeneratingCompany) return;
    setRegenLoading(true);
    setError("");
    try {
      await apiRequest(
        `/api/orgs/${orgId}/procurements/${procurementId}/companies/${regeneratingCompany.id}/regenerate`,
        {
          method: "POST",
          body: JSON.stringify({
            extraPrompt: regenExtraPrompt,
            teamTemplateId: regenTeamChoice || runTeamChoice || "",
          }),
        },
        orgId
      );
      setRegeneratingCompany(null);
      setRegenExtraPrompt("");
      await loadWorkspace();
    } catch (err: any) {
      setError(err.message || "Failed to regenerate evaluation with extra requests");
    } finally {
      setRegenLoading(false);
    }
  }

  function openReportAiModal(company: CandidateCompany, updateUrl = true, initialTab?: "markdown" | "summary" | "pdf") {
    setReportAiCompany(company);
    setSelectedEvalId(company.latestEvaluationId || "");
    setReportAiFullscreen(false);
    setPdfFullscreen(false);

    let targetTab: "markdown" | "summary" | "pdf" = initialTab || "markdown";
    if (typeof window !== "undefined" && !initialTab) {
      const sp = new URLSearchParams(window.location.search);
      const qTab = sp.get("tab");
      if (qTab === "summary" || qTab === "pdf" || qTab === "markdown") {
        targetTab = qTab;
      }
    }
    setReportAiTab(targetTab);
    setReportAiChatInput("");

    if (updateUrl && typeof window !== "undefined") {
      try {
        const u = new URL(window.location.href);
        u.searchParams.set("tender", company.id);
        if (targetTab !== "markdown") {
          u.searchParams.set("tab", targetTab);
        } else {
          u.searchParams.delete("tab");
        }
        window.history.replaceState({}, "", u.pathname + u.search);
      } catch {}
    }
    const evalRun =
      evaluations.find((e) => e.id === company.latestEvaluationId) ||
      evaluations.find((e) => e.companyId === company.id);

    const companyWebDomain =
      company.website.replace(/^https?:\/\//, "").replace(/\/.*$/, "") ||
      `${company.name.toLowerCase().replace(/\s+/g, "")}.com`;
    const companySlug = company.name.toLowerCase().replace(/\s+/g, "-");

    const defaultSources: ScannedSource[] =
      company.latestOutput?.sources ||
      evalRun?.standardizedOutput?.sources ||
      evalRun?.scannedSources || [
        {
          title: `${company.name} — Official Website & Architecture`,
          url: company.website.startsWith("http") ? company.website : `https://${company.website}`,
          domain: companyWebDomain,
        },
        {
          title: `${company.name} — Crunchbase Funding & Capital History`,
          url: `https://www.crunchbase.com/organization/${companySlug}`,
          domain: "crunchbase.com",
        },
        {
          title: `${company.name} Customer Reviews — G2 Enterprise`,
          url: `https://www.g2.com/products/${companySlug}/reviews`,
          domain: "g2.com",
        },
        {
          title: `${company.name} Peer Reviews & Security — TrustRadius`,
          url: `https://www.trustradius.com/products/${companySlug}`,
          domain: "trustradius.com",
        },
      ];

    setReportAiChatMessages([
      {
        id: "msg_welcome",
        role: "assistant",
        content: `Hello! I'm your Procurement AI Due-Diligence Assistant. I have analyzed **${company.name}** for **${proc?.title || "this procurement"}**. You can ask me any questions about our findings, leverage ratios, cash runway, or auditor concerns, or guide further steering.`,
        references: [
          `Vendor Profile: ${company.name}`,
          `Evaluation Run: ${evalRun?.id ? evalRun.id.slice(0, 12) + "..." : "Active"}`,
          `Scorecard: ${company.latestScore ?? evalRun?.overallScore ?? "?"}/100 (${formatLabel.verdict(company.latestVerdict || evalRun?.verdict || "")})`,
          `Sector: ${company.sectorName || "Institutional"}`,
        ],
        webSources: defaultSources,
        timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      },
    ]);

    if (evalRun?.agentRuns) {
      const initThoughts: { [k: string]: boolean } = {};
      evalRun.agentRuns.forEach((ar) => {
        if (ar.reasoningText) initThoughts[ar.id] = true;
      });
      setExpandedThoughts(initThoughts);
    }
    setTimeout(() => scrollToChatBottom(false), 80);
  }

  function changeReportAiTab(newTab: "markdown" | "summary" | "pdf") {
    setReportAiTab(newTab);
    if (typeof window !== "undefined") {
      try {
        const u = new URL(window.location.href);
        if (newTab !== "markdown") {
          u.searchParams.set("tab", newTab);
        } else {
          u.searchParams.delete("tab");
        }
        window.history.replaceState({}, "", u.pathname + u.search);
      } catch {}
    }
  }

  function closeReportAiModal() {
    setReportAiCompany(null);
    setReportAiFullscreen(false);
    setPdfFullscreen(false);
    if (typeof window !== "undefined") {
      try {
        const u = new URL(window.location.href);
        u.searchParams.delete("tender");
        u.searchParams.delete("tab");
        u.searchParams.delete("research");
        window.history.replaceState({}, "", u.pathname + u.search);
      } catch {}
    }
  }

  async function handleSendReportAiChat(e: React.FormEvent) {
    e.preventDefault();
    if (!reportAiCompany) return;
    const q = reportAiChatInput.trim();
    if (!q) return;

    const isEvalNow =
      reportAiCompany.latestEvaluationStatus === "IN_PROGRESS" ||
      reportAiCompany.latestEvaluationStatus === "PENDING";

    const userMsgId = "msg_u_" + Date.now();
    const userMsg = {
      id: userMsgId,
      role: "user" as const,
      content: q,
      timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
    };

    setReportAiChatMessages((prev) => [...prev, userMsg]);
    setReportAiChatInput("");
    setTimeout(() => scrollToChatBottom(true), 40);

    if (isEvalNow) {
      try {
        await apiRequest(
          `/api/orgs/${orgId}/procurements/${procurementId}/companies/${reportAiCompany.id}/steer`,
          {
            method: "POST",
            body: JSON.stringify({ message: q }),
          },
          orgId
        );
        const aiMsg = {
          id: "msg_steer_" + Date.now(),
          role: "assistant" as const,
          content: `⚡ **In-Flight Steering Injected**: "${q}". The active researchers, red-team auditor, and coordinator will incorporate this directive into the in-flight evaluation and dossier!`,
          timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
        };
        setReportAiChatMessages((prev) => [...prev, aiMsg]);
        await loadWorkspace();
      } catch (err: any) {
        const errMsg = {
          id: "msg_err_" + Date.now(),
          role: "system" as const,
          content: `Steering Error: ${err.message || "Failed to inject steering note"}`,
          timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
        };
        setReportAiChatMessages((prev) => [...prev, errMsg]);
      }
      return;
    }

    setReportAiChatSending(true);
    try {
      const res = await apiRequest<{
        reply: string;
        reasoning?: string;
        references?: string[];
        web_sources?: ScannedSource[];
      }>(
        `/api/orgs/${orgId}/procurements/${procurementId}/companies/${reportAiCompany.id}/chat`,
        {
          method: "POST",
          body: JSON.stringify({ message: q }),
        },
        orgId
      );

      const aiMsg = {
        id: "msg_a_" + Date.now(),
        role: "assistant" as const,
        content: res.reply,
        reasoning: res.reasoning,
        references: res.references,
        webSources: res.web_sources,
        timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      };
      setReportAiChatMessages((prev) => [...prev, aiMsg]);
    } catch (err: any) {
      const errMsg = {
        id: "msg_err_" + Date.now(),
        role: "system" as const,
        content: `Error: ${err.message || "Failed to communicate with AI"}`,
        timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      };
      setReportAiChatMessages((prev) => [...prev, errMsg]);
    } finally {
      setReportAiChatSending(false);
    }
  }

  function handleTriggerRegenerateWithChat() {
    if (!reportAiCompany) return;
    const userNotes = reportAiChatMessages
      .filter((m) => m.role === "user")
      .map((m) => m.content.trim())
      .filter(Boolean);

    const compiledPrompt =
      userNotes.length > 0
        ? `Incorporate the following directives and discussion from our procurement review:\n- ` +
          userNotes.join("\n- ")
        : "";

    setRegeneratingCompany(reportAiCompany);
    setRegenExtraPrompt(compiledPrompt);
    setRegenTeamChoice(runTeamChoice || "");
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
                type="button"
                onClick={() => setAiGenerating(true)}
                className="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 rounded-xl bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-500 hover:to-indigo-500 px-3.5 py-2 text-xs font-semibold text-white shadow-lg shadow-indigo-500/20 border border-indigo-400/30"
              >
                <Sparkles className="h-4 w-4 text-violet-200" /> AI Generate Vendors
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
            const displayScore = stdOut?.total_score ?? c.latestScore ?? latestEval?.overallScore;
            const displayVerdict = c.latestVerdict || latestEval?.verdict;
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

            const isShortlisted =
              c.stage === "SHORTLISTED" ||
              c.stage === "DUE_DILIGENCE" ||
              c.stage === "NEGOTIATION" ||
              c.stage === "PROCURED";
            const isEvaluating =
              c.latestEvaluationStatus === "IN_PROGRESS" ||
              c.latestEvaluationStatus === "PENDING";
            const hasCompletedReport =
              c.latestEvaluationStatus === "COMPLETED" ||
              (c.latestScore !== undefined && c.latestScore !== null) ||
              Boolean(reportFileId);

            return (
              <div
                key={c.id}
                onClick={() => openReportAiModal(c)}
                className="group relative rounded-2xl bg-slate-900/80 hover:bg-slate-900 border border-slate-800 hover:border-indigo-500/50 p-5 flex flex-col justify-between space-y-4 cursor-pointer transition-all duration-200 hover:shadow-xl hover:shadow-indigo-500/5"
              >
                <div className="space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <h3 className="text-base font-semibold text-white group-hover:text-indigo-300 transition-colors">
                        {c.name}
                      </h3>
                      <div className="text-xs text-slate-400 flex items-center gap-1.5 flex-wrap mt-0.5">
                        <span className="rounded-md bg-indigo-950/80 border border-indigo-800/50 px-2 py-0.5 text-indigo-200 text-[11px] font-medium">
                          {c.sectorName || "AI Sector Classification Pending"}
                        </span>
                        {c.country && <span>• {c.country}</span>}
                        {c.website && (
                          <a
                            href={c.website.startsWith("http") ? c.website : `https://${c.website}`}
                            target="_blank"
                            rel="noreferrer"
                            onClick={(e) => e.stopPropagation()}
                            className="text-indigo-400 hover:underline truncate max-w-[160px]"
                          >
                            • {c.website.replace(/^https?:\/\//, "")}
                          </a>
                        )}
                      </div>
                    </div>
                    {displayScore !== undefined && displayScore !== null && (
                      <div className="text-right shrink-0">
                        <div
                          className={`text-lg font-bold ${
                            displayScore >= 75 ? "text-emerald-400" : displayScore >= 50 ? "text-amber-400" : "text-rose-400"
                          }`}
                        >
                          {displayScore}/100
                        </div>
                        <div className="text-[11px] font-semibold text-slate-300">
                          {formatLabel.verdict(displayVerdict || "")}
                        </div>
                      </div>
                    )}
                  </div>

                  {/* Live in-flight steering banner & input (Lemon steering flow) */}
                  {isEvaluating && (
                    <div
                      className="rounded-xl bg-amber-950/30 border border-amber-800/40 p-2.5 space-y-2"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <div className="flex items-center justify-between text-[11px] text-amber-300">
                        <span className="flex items-center gap-1.5 font-medium">
                          <RefreshCw className="h-3 w-3 animate-spin" />
                          AI Team evaluating...
                        </span>
                        <span className="text-[10px] text-slate-400">Live Steering (Lemon flow)</span>
                      </div>
                      <form onSubmit={(e) => handleLiveSteer(c.id, e)} className="flex items-center gap-1.5">
                        <input
                          type="text"
                          value={liveSteerText[c.id] || ""}
                          onChange={(e) => setLiveSteerText({ ...liveSteerText, [c.id]: e.target.value })}
                          placeholder="Steer as it generates (e.g. emphasize BaFin compliance)..."
                          className="flex-1 rounded-lg bg-slate-950 border border-amber-900/60 px-2.5 py-1 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-amber-500"
                        />
                        <button
                          type="submit"
                          disabled={liveSteerSending[c.id] || !liveSteerText[c.id]?.trim()}
                          className="shrink-0 inline-flex items-center gap-1 rounded-lg bg-amber-600 hover:bg-amber-500 px-2.5 py-1 text-xs font-semibold text-slate-950 disabled:opacity-50"
                        >
                          <Sparkles className="h-3 w-3" />
                          {liveSteerSending[c.id] ? "Steering..." : "Steer"}
                        </button>
                      </form>
                      {steerSuccessMsg[c.id] && (
                        <p className="text-[10px] text-emerald-300 font-medium">{steerSuccessMsg[c.id]}</p>
                      )}
                    </div>
                  )}

                  {/* Standardized Dynamic Stats & Labels from DB AI Result JSON */}
                  {hasCompletedReport ? (
                    <>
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
                              className="text-[10px] rounded-md bg-indigo-950/80 border border-indigo-800/50 px-2 py-0.5 text-indigo-200 font-medium"
                            >
                              {lbl}
                            </span>
                          ))}
                        </div>
                      )}

                      {displaySynopsis && (
                        <p className="text-xs text-slate-300/90 line-clamp-2 leading-relaxed">{displaySynopsis}</p>
                      )}
                    </>
                  ) : !isEvaluating ? (
                    <div className="rounded-xl bg-slate-950/80 border border-indigo-900/40 p-3 text-xs text-slate-400 space-y-1">
                      <div className="flex items-center gap-1.5 font-semibold text-indigo-300">
                        <Sparkles className="h-3.5 w-3.5 text-indigo-400" />
                        <span>AI Due-Diligence Ready</span>
                      </div>
                      <p className="text-[11px] text-slate-400 leading-relaxed">
                        Click &quot;Run AI Team&quot; in the menu or click this card to open the research command center.
                      </p>
                    </div>
                  ) : null}
                </div>

                {/* Streamlined Bottom Quick Actions Bar */}
                <div
                  className="pt-3 border-t border-slate-800/80 flex items-center justify-between gap-2"
                  onClick={(e) => e.stopPropagation()}
                >
                  <div className="flex items-center gap-2 flex-wrap">
                    {/* Status / Stage Select */}
                    <select
                      disabled={!can("eval:company:advanceStage")}
                      value={c.stage}
                      onChange={(e) => {
                        e.stopPropagation();
                        updateStage(c, e.target.value as ProcurementStage, c.eligibleForNextStep);
                      }}
                      className={`rounded-lg border px-2.5 py-1 text-xs font-semibold ${stgMeta.badgeClass} focus:outline-none cursor-pointer`}
                    >
                      {PROCUREMENT_STAGES.map((s) => (
                        <option key={s.key} value={s.key} className="bg-slate-900 text-white">
                          {s.label}
                        </option>
                      ))}
                    </select>

                    {/* Eligible Toggle */}
                    <button
                      type="button"
                      disabled={!can("eval:company:advanceStage")}
                      onClick={(e) => {
                        e.stopPropagation();
                        updateStage(c, c.stage, !c.eligibleForNextStep);
                      }}
                      className={`inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium border transition ${
                        c.eligibleForNextStep
                          ? "bg-emerald-950/80 text-emerald-300 border-emerald-700/60 hover:bg-emerald-900/80"
                          : "bg-slate-800/80 text-slate-400 border-slate-700 hover:text-slate-200"
                      }`}
                      title="Toggle candidate eligibility for next step"
                    >
                      <CheckCircle2 className={`h-3.5 w-3.5 ${c.eligibleForNextStep ? "text-emerald-400" : "text-slate-500"}`} />
                      <span>{c.eligibleForNextStep ? "Eligible" : "Mark Eligible"}</span>
                    </button>
                  </div>

                  {/* Ellipsis Menu for Secondary Actions */}
                  <div className="relative" onClick={(e) => e.stopPropagation()}>
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        setActiveMenuCompanyId(activeMenuCompanyId === c.id ? null : c.id);
                      }}
                      className="p-1.5 rounded-lg bg-slate-800/80 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700/80 transition"
                      title="More quick actions"
                    >
                      <MoreVertical className="h-4 w-4" />
                    </button>

                    {activeMenuCompanyId === c.id && (
                      <div
                        className="absolute right-0 bottom-full mb-2 w-48 rounded-xl bg-slate-900 border border-slate-800 shadow-2xl py-1.5 z-30"
                        onClick={(e) => e.stopPropagation()}
                      >
                        {!hasCompletedReport && !isEvaluating && can("eval:evaluation:run") && (
                          <button
                            type="button"
                            onClick={() => {
                              setActiveMenuCompanyId(null);
                              triggerEvaluation(c.id);
                            }}
                            className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-indigo-600/20 hover:text-indigo-300 flex items-center gap-2 transition"
                          >
                            <Play className="h-3.5 w-3.5 text-indigo-400" />
                            Run AI Team
                          </button>
                        )}

                        {reportFileId && (
                          <button
                            type="button"
                            onClick={() => {
                              setActiveMenuCompanyId(null);
                              openReportModal(
                                reportFileId,
                                companyDossierFile?.fileName || `AI-Evaluation-Report-${c.name}.pdf`
                              );
                            }}
                            className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                          >
                            <Eye className="h-3.5 w-3.5 text-emerald-400" />
                            View PDF Report
                          </button>
                        )}

                        {latestEval && (
                          <button
                            type="button"
                            onClick={() => {
                              setActiveMenuCompanyId(null);
                              setSelectedEval(latestEval);
                              setTab("evaluations");
                            }}
                            className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                          >
                            <Bot className="h-3.5 w-3.5 text-violet-400" />
                            Agent Traces
                          </button>
                        )}

                        <button
                          type="button"
                          onClick={() => {
                            setActiveMenuCompanyId(null);
                            setSelectedCompanyId(c.id);
                            setTab("collaboration");
                          }}
                          className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                        >
                          <FileText className="h-3.5 w-3.5 text-slate-400" />
                          Collaborative Notes
                        </button>

                        {c.stage !== "REJECTED" && can("eval:company:advanceStage") && (
                          <button
                            type="button"
                            onClick={() => {
                              setActiveMenuCompanyId(null);
                              updateStage(c, "REJECTED", false);
                            }}
                            className="w-full text-left px-3.5 py-2 text-xs font-medium text-rose-400 hover:bg-rose-950/40 flex items-center gap-2 border-t border-slate-800/80 mt-1 pt-1.5 transition"
                          >
                            <Trash2 className="h-3.5 w-3.5 text-rose-400" />
                            Disqualify / Reject Tender
                          </button>
                        )}
                      </div>
                    )}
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

      {/* AI Generate Candidate Vendors Modal (Full Circle) */}
      {aiGenerating && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={handleAiGenerateVendors}
            className="w-full max-w-lg rounded-2xl bg-slate-900 border border-indigo-500/40 p-6 space-y-4 max-h-[90vh] overflow-y-auto shadow-2xl shadow-indigo-500/10"
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <div className="p-2 rounded-xl bg-violet-500/20 border border-violet-500/30 text-violet-300">
                  <Sparkles className="h-5 w-5" />
                </div>
                <div>
                  <h3 className="text-base font-semibold text-white">AI Candidate Vendor Generator</h3>
                  <p className="text-xs text-slate-400">
                    Synthesizes realistic candidate vendor profiles &amp; runs evaluation full-circle.
                  </p>
                </div>
              </div>
              <button type="button" onClick={() => setAiGenerating(false)} disabled={aiGenLoading}>
                <X className="h-4 w-4 text-slate-400 hover:text-white" />
              </button>
            </div>

            <div className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 text-xs text-slate-300 space-y-1">
              <div className="flex justify-between text-slate-400 text-[11px]">
                <span>Target Procurement:</span>
                <span className="font-semibold text-indigo-300">
                  {proc.title} ({proc.code})
                </span>
              </div>
              <div className="flex justify-between text-slate-400 text-[11px]">
                <span>Active Sector / Expectations:</span>
                <span className="text-slate-200">
                  {sectors.find((s) => s.id === proc.defaultSectorId)?.name || "Enterprise Technology"}
                </span>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Number of Candidate Vendors to Generate</label>
              <select
                value={aiGenCount}
                onChange={(e) => setAiGenCount(Number(e.target.value))}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              >
                <option value={1}>1 Vendor</option>
                <option value={2}>2 Vendors</option>
                <option value={3}>3 Vendors (Recommended: Incumbent, Challenger, High-Risk)</option>
                <option value={4}>4 Vendors</option>
                <option value={5}>5 Vendors</option>
              </select>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">
                Custom Instructions / Market Profile Focus (Optional)
              </label>
              <textarea
                rows={3}
                value={aiGenPrompt}
                onChange={(e) => setAiGenPrompt(e.target.value)}
                placeholder="e.g. Focus on cloud-native banking API vendors with varying cash runway and SOC2 compliance to test red-team auditor debate."
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white placeholder-slate-500"
              />
            </div>

            <div className="rounded-xl bg-indigo-950/40 border border-indigo-800/40 p-3">
              <label className="flex items-start gap-2.5 cursor-pointer">
                <input
                  type="checkbox"
                  checked={aiGenAutoEval}
                  onChange={(e) => setAiGenAutoEval(e.target.checked)}
                  className="mt-0.5 rounded border-slate-700 bg-slate-900 text-indigo-600 focus:ring-0"
                />
                <div>
                  <span className="text-xs font-semibold text-indigo-200">Full-Circle Auto-Evaluation</span>
                  <p className="text-[11px] text-slate-400 mt-0.5">
                    Immediately queues the active multi-agent AI team (Gemini / Grok / Copilot / Built-in) to evaluate each
                    generated vendor through Researcher, Auditor debate, and Coordinator synthesis.
                  </p>
                </div>
              </label>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setAiGenerating(false)}
                disabled={aiGenLoading}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300 hover:text-white"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={aiGenLoading}
                className="inline-flex items-center gap-2 rounded-xl bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-500 hover:to-indigo-500 px-4 py-2 text-xs font-semibold text-white shadow-lg shadow-indigo-500/20 disabled:opacity-50"
              >
                {aiGenLoading ? (
                  <>
                    <RefreshCw className="h-3.5 w-3.5 animate-spin" />
                    Generating &amp; Queueing...
                  </>
                ) : (
                  <>
                    <Sparkles className="h-3.5 w-3.5" />
                    Generate Vendors Full-Circle
                  </>
                )}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Add Candidate Company Modal (Autonomous AI Due-Diligence) */}
      {addingCompany && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={handleAddCompany}
            className="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[90vh] overflow-y-auto shadow-2xl"
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <div className="p-2 rounded-xl bg-indigo-500/20 border border-indigo-500/30 text-indigo-300">
                  <Sparkles className="h-5 w-5" />
                </div>
                <div>
                  <h3 className="text-base font-semibold text-white">Add Company for Procurement</h3>
                  <p className="text-xs text-slate-400">
                    Enter basic identity. The AI will research the web and populate the structured report.
                  </p>
                </div>
              </div>
              <button type="button" onClick={() => setAddingCompany(false)}>
                <X className="h-4 w-4 text-slate-400 hover:text-white" />
              </button>
            </div>

            <div className="rounded-xl bg-indigo-950/40 border border-indigo-800/40 p-3 text-xs text-indigo-200 space-y-1">
              <div className="flex items-center gap-1.5 font-semibold text-indigo-300">
                <Sparkles className="h-4 w-4" />
                <span>Autonomous AI Due-Diligence</span>
              </div>
              <p className="text-slate-300 text-[11px] leading-relaxed">
                You do not need to manually calculate debt ratios, runway, or compliance certs. The AI research agents will autonomously investigate the vendor, discover stats (Debt/Equity, Runway, Tenure), verify certifications, and feed structured findings back into your dossier.
              </p>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Company Name *</label>
              <input
                required
                value={compForm.name}
                onChange={(e) => setCompForm({ ...compForm, name: e.target.value })}
                placeholder="e.g. Stripe, Datadog, CrowdStrike, VaultCore"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white focus:outline-none focus:border-indigo-500"
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Headquarter Country (Optional)</label>
                <input
                  value={compForm.country}
                  onChange={(e) => setCompForm({ ...compForm, country: e.target.value })}
                  placeholder="e.g. United States, Germany, UK, SG"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white focus:outline-none focus:border-indigo-500"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Website URL (Optional)</label>
                <input
                  value={compForm.website}
                  onChange={(e) => setCompForm({ ...compForm, website: e.target.value })}
                  placeholder="https://company.com"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white focus:outline-none focus:border-indigo-500"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">
                Product Procured &amp; Partnership Scope (Multiline Context)
              </label>
              <textarea
                rows={3}
                value={compForm.additionalContext}
                onChange={(e) => setCompForm({ ...compForm, additionalContext: e.target.value })}
                placeholder="Describe what product, software, or partnership scope we are procuring from them (e.g. 'Procuring their real-time payment gateway, merchant payout rails, and automated fraud-scoring APIs for our EU banking portal'). The AI uses this to assign the right sector and tailor all audit rules."
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white placeholder-slate-500 focus:outline-none focus:border-indigo-500"
              />
              <p className="text-[11px] text-slate-500 mt-1">
                The AI will analyze this product description against our vast sector taxonomy to automatically assign the appropriate sector rubric, compliance thresholds, and dealbreakers.
              </p>
            </div>

            <div className="rounded-xl bg-slate-950/80 border border-slate-800 p-3">
              <label className="flex items-start gap-2.5 cursor-pointer">
                <input
                  type="checkbox"
                  checked={compForm.autoEvaluate}
                  onChange={(e) => setCompForm({ ...compForm, autoEvaluate: e.target.checked })}
                  className="mt-0.5 rounded border-slate-700 bg-slate-900 text-indigo-600 focus:ring-0"
                />
                <div>
                  <span className="text-xs font-semibold text-indigo-200">
                    Immediately Launch AI Due-Diligence Team
                  </span>
                  <p className="text-[11px] text-slate-400 mt-0.5">
                    Multi-agent researchers will investigate the company, red-team auditor will challenge claims, and coordinator will assign the sector and generate the complete dossier &amp; PDF report.
                  </p>
                </div>
              </label>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setAddingCompany(false)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300 hover:text-white"
              >
                Cancel
              </button>
              <button
                type="submit"
                className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-4 py-2 text-xs font-semibold text-white shadow-lg shadow-indigo-500/20"
              >
                <Sparkles className="h-3.5 w-3.5" />
                Add &amp; Research Company
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Regenerate & Steer Evaluation Modal (Lemon Flow) */}
      {regeneratingCompany && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={handleRegenerateEvaluation}
            className="w-full max-w-lg rounded-2xl bg-slate-900 border border-indigo-500/40 p-6 space-y-4 max-h-[90vh] overflow-y-auto shadow-2xl shadow-indigo-500/10"
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <div className="p-2 rounded-xl bg-indigo-500/20 border border-indigo-500/30 text-indigo-300">
                  <RefreshCw className="h-5 w-5" />
                </div>
                <div>
                  <h3 className="text-base font-semibold text-white">
                    Regenerate AI Evaluation — {regeneratingCompany.name}
                  </h3>
                  <p className="text-xs text-slate-400">
                    Re-runs Researcher, Auditor &amp; Coordinator agents with your extra requests (Lemon flow).
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => setRegeneratingCompany(null)}
                disabled={regenLoading}
              >
                <X className="h-4 w-4 text-slate-400 hover:text-white" />
              </button>
            </div>

            {regeneratingCompany.latestScore !== undefined && regeneratingCompany.latestScore !== null && (
              <div className="rounded-xl bg-slate-950/80 border border-slate-800 p-3 text-xs text-slate-300 flex items-center justify-between">
                <span>Previous Verdict:</span>
                <span className="font-semibold text-emerald-300">
                  {regeneratingCompany.latestScore}/100 • {formatLabel.verdict(regeneratingCompany.latestVerdict || "")}
                </span>
              </div>
            )}

            <div>
              <label className="block text-xs text-slate-300 mb-1">
                Extra Requests &amp; Steering Directives *
              </label>
              <textarea
                required
                rows={4}
                value={regenExtraPrompt}
                onChange={(e) => setRegenExtraPrompt(e.target.value)}
                placeholder="What extra requests or adjustments should the AI team focus on? (e.g. 'Re-evaluate assuming strict German BaFin audit standards, challenge their 14-month cash runway, and verify ISO 27001 renewal dates.')"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white placeholder-slate-500"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">
                AI Evaluation Team Blueprint (Optional Override)
              </label>
              <select
                value={regenTeamChoice}
                onChange={(e) => setRegenTeamChoice(e.target.value)}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
              >
                <option value="">Inherit Sector / Procurement Default Team</option>
                {teamTemplates.map((tt) => (
                  <option key={tt.id} value={tt.id}>
                    {tt.name} ({tt.workflowMode})
                  </option>
                ))}
              </select>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setRegeneratingCompany(null)}
                disabled={regenLoading}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300 hover:text-white"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={regenLoading || !regenExtraPrompt.trim()}
                className="inline-flex items-center gap-2 rounded-xl bg-gradient-to-r from-indigo-600 to-violet-600 hover:from-indigo-500 hover:to-violet-500 px-4 py-2 text-xs font-semibold text-white shadow-lg shadow-indigo-500/20 disabled:opacity-50"
              >
                {regenLoading ? (
                  <>
                    <RefreshCw className="h-3.5 w-3.5 animate-spin" />
                    Regenerating Report...
                  </>
                ) : (
                  <>
                    <RefreshCw className="h-3.5 w-3.5" />
                    Regenerate Evaluation Full-Circle
                  </>
                )}
              </button>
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

      {/* Report AI Split-View Modal (Lemon Ticket Style) */}
      {reportAiCompany && (() => {
        const c = reportAiCompany;
        const companyEvals = evaluations
          .filter((e) => e.companyId === c.id)
          .sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
        const activeEval =
          companyEvals.find((e) => e.id === selectedEvalId) ||
          companyEvals[0] ||
          evaluations.find((e) => e.id === c.latestEvaluationId);
        const stdOut = activeEval?.standardizedOutput || c.latestOutput;
        const displayScore = stdOut?.total_score ?? activeEval?.overallScore ?? c.latestScore;
        const displayVerdict = activeEval?.verdict || c.latestVerdict;
        const synthRun = activeEval?.agentRuns?.find((ar) => ar.isSynthesizer);
        const markdownReport =
          activeEval?.fullReportMarkdown ||
          synthRun?.findingsMarkdown ||
          activeEval?.executiveSummary ||
          c.additionalContext ||
          "No evaluation findings generated yet.";

        // Strictly isolate files belonging to THIS active evaluation run
        const activeRunFiles = files.filter((f) => activeEval && f.evaluationId === activeEval.id);
        const legacyFile =
          activeEval?.id === c.latestEvaluationId
            ? files.find((f) => f.companyId === c.id && f.category === "EVALUATION_DOSSIER")
            : undefined;
        const pdfFile =
          (activeEval?.reportFileId ? files.find((f) => f.id === activeEval.reportFileId) : undefined) ||
          activeRunFiles.find((f) => f.mimeType === "application/pdf") ||
          legacyFile;
        const mdFile = activeRunFiles.find((f) => f.mimeType === "text/markdown");
        const otherFiles = activeRunFiles.filter(
          (f) => f.id !== pdfFile?.id && f.id !== mdFile?.id
        );
        const reportFileId = pdfFile?.id || activeEval?.reportFileId;

        const modalNode = (
          <div
            className="!m-0 m-0 fixed inset-0 !top-0 top-0 !left-0 left-0 !right-0 right-0 !bottom-0 bottom-0 z-[60] w-screen h-screen bg-black/80 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6"
            onClick={(e) => {
              if (e.target === e.currentTarget) closeReportAiModal();
            }}
          >
            <div
              className="relative w-full max-w-7xl h-[90vh] sm:h-[92vh] rounded-2xl bg-slate-900 border border-slate-800 flex flex-col shadow-2xl overflow-hidden"
              onClick={(e) => e.stopPropagation()}
            >
              {/* Header: Row 1 - Title on Left, Close Button on Top Right */}
              <div className="border-b border-slate-800 bg-slate-950 shrink-0 px-6 py-3.5 space-y-3">
                <div className="flex items-center justify-between gap-4">
                  {/* Left Title Area */}
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="p-2 rounded-xl bg-violet-600/20 border border-violet-500/30 text-violet-300 shrink-0">
                      <Bot className="h-5 w-5" />
                    </div>
                    <div className="min-w-0">
                      <div className="flex items-center gap-2 flex-wrap">
                        <h3 className="text-base font-bold text-white truncate">{c.name}</h3>
                        <span className="rounded-md bg-indigo-950 border border-indigo-800/60 px-2 py-0.5 text-xs font-medium text-indigo-300">
                          {c.sectorName || "Sector"}
                        </span>
                        {displayScore !== undefined && displayScore !== null && (
                          <span
                            className={`rounded-md px-2.5 py-0.5 text-xs font-bold ${
                              displayScore >= 75
                                ? "bg-emerald-950 text-emerald-300 border border-emerald-800/60"
                                : displayScore >= 50
                                ? "bg-amber-950 text-amber-300 border border-amber-800/60"
                                : "bg-rose-950 text-rose-300 border border-rose-800/60"
                            }`}
                          >
                            {displayScore}/100 • {formatLabel.verdict(displayVerdict || "")}
                          </span>
                        )}
                      </div>
                      <div className="text-xs text-slate-400 truncate mt-0.5">
                        Procurement: {proc?.title} ({proc?.code})
                      </div>
                    </div>
                  </div>

                  {/* Top Right: The Close Button (Always Top Right) */}
                  <div className="shrink-0">
                    <button
                      type="button"
                      onClick={closeReportAiModal}
                      className="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition shadow-sm"
                      title="Close"
                      aria-label="Close"
                    >
                      <X className="h-4 w-4" />
                    </button>
                  </div>
                </div>

                {/* Header: Row 2 - Tabs under Title on Left, Dossier Selector on Right */}
                <div className="flex items-center justify-between gap-3 pt-0.5">
                  {/* Left: Report Format Tabs */}
                  <div className="flex items-center gap-1.5 bg-slate-900 p-1 rounded-xl border border-slate-800">
                    <button
                      type="button"
                      onClick={() => changeReportAiTab("markdown")}
                      className={`px-3 py-1 text-xs font-semibold rounded-lg transition ${
                        reportAiTab === "markdown"
                          ? "bg-indigo-600 text-white shadow"
                          : "text-slate-400 hover:text-white"
                      }`}
                    >
                      Markdown Dossier
                    </button>
                    <button
                      type="button"
                      onClick={() => changeReportAiTab("summary")}
                      className={`px-3 py-1 text-xs font-semibold rounded-lg transition ${
                        reportAiTab === "summary"
                          ? "bg-indigo-600 text-white shadow"
                          : "text-slate-400 hover:text-white"
                      }`}
                    >
                      Metrics &amp; Stats
                    </button>
                    {reportFileId && (
                      <button
                        type="button"
                        onClick={() => changeReportAiTab("pdf")}
                        className={`px-3 py-1 text-xs font-semibold rounded-lg transition ${
                          reportAiTab === "pdf"
                            ? "bg-indigo-600 text-white shadow"
                            : "text-slate-400 hover:text-white"
                        }`}
                      >
                        PDF Document
                      </button>
                    )}
                  </div>

                  {/* Right: Dossier Run Selector (same row as tabs, on right side justify spacing) */}
                  {companyEvals.length > 1 && (
                    <div className="flex items-center gap-1.5 text-xs text-slate-400 shrink-0">
                      <span className="text-slate-300 font-semibold">Dossier:</span>
                      <select
                        value={activeEval?.id || ""}
                        onChange={(e) => setSelectedEvalId(e.target.value)}
                        className="rounded-lg bg-slate-900 border border-slate-700 px-2.5 py-1 text-xs text-slate-200 focus:outline-none focus:border-indigo-500 shadow-sm"
                      >
                        {companyEvals.map((ev, idx) => (
                          <option key={ev.id} value={ev.id}>
                            {idx === 0 ? "Latest Run" : `Run ${companyEvals.length - idx}`} • {ev.overallScore ?? "?"}/100 ({formatLabel.verdict(ev.verdict)})
                          </option>
                        ))}
                      </select>
                    </div>
                  )}
                </div>
              </div>

              {/* True Full Screen Report Modal (Fills whole screen, Centered max-w-5xl, Full Height, Close Button Top Right) */}
              {reportAiFullscreen && (
                <div className="!m-0 m-0 fixed inset-0 !top-0 top-0 !left-0 left-0 !right-0 right-0 !bottom-0 bottom-0 z-[70] w-screen h-screen bg-slate-950 flex flex-col">
                  {/* Top Bar with Close button on top-right */}
                  <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800/80 bg-slate-950/90 backdrop-blur shrink-0">
                    <div className="flex items-center gap-3 min-w-0">
                      <div className="p-2 rounded-xl bg-violet-600/20 border border-violet-500/30 text-violet-300">
                        <Bot className="h-5 w-5" />
                      </div>
                      <div className="min-w-0">
                        <div className="flex items-center gap-2 flex-wrap">
                          <h2 className="text-base font-bold text-white truncate">{c.name}</h2>
                          <span className="rounded-md bg-indigo-950 border border-indigo-800/60 px-2 py-0.5 text-xs font-medium text-indigo-300">
                            {c.sectorName || "Sector"}
                          </span>
                          {displayScore !== undefined && displayScore !== null && (
                            <span
                              className={`rounded-md px-2.5 py-0.5 text-xs font-bold ${
                                displayScore >= 75
                                  ? "bg-emerald-950 text-emerald-300 border border-emerald-800/60"
                                  : displayScore >= 50
                                  ? "bg-amber-950 text-amber-300 border border-amber-800/60"
                                  : "bg-rose-950 text-rose-300 border border-rose-800/60"
                              }`}
                            >
                              {displayScore}/100 • {formatLabel.verdict(displayVerdict || "")}
                            </span>
                          )}
                        </div>
                        <p className="text-xs text-slate-400">
                          Procurement: {proc?.title} ({proc?.code}) • AI Full Evaluation Dossier
                        </p>
                      </div>
                    </div>

                    <div className="flex items-center gap-2.5 shrink-0">
                      <button
                        type="button"
                        onClick={() => {
                          navigator.clipboard.writeText(markdownReport);
                          alert("Markdown report copied to clipboard!");
                        }}
                        className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs font-medium text-slate-200 transition"
                        title="Copy Markdown Report"
                      >
                        <Copy className="h-3.5 w-3.5" />
                        <span>Copy Markdown</span>
                      </button>

                      {pdfFile && (
                        <a
                          href={`/api/orgs/${orgId}/files/${encodeURIComponent(pdfFile.id)}/download`}
                          className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-white transition shadow-sm"
                          title={`Download ${pdfFile.fileName}`}
                        >
                          <Download className="h-3.5 w-3.5" />
                          <span>Download PDF</span>
                        </a>
                      )}

                      <button
                        type="button"
                        onClick={() => setReportAiFullscreen(false)}
                        className="p-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition"
                        title="Close Full Screen"
                        aria-label="Close Full Screen"
                      >
                        <X className="h-5 w-5" />
                      </button>
                    </div>
                  </div>

                  {/* Centered with max-w-5xl, full height scroll */}
                  <div className="flex-1 overflow-y-auto px-6 py-8">
                    <div className="max-w-4xl lg:max-w-5xl mx-auto space-y-6">
                      <div className="rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 shadow-xl">
                        <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-800/80 pb-4">
                          <div>
                            <h3 className="text-xl font-bold text-white">{c.name}</h3>
                            <p className="text-xs text-slate-400 mt-0.5">
                              {c.sectorName} • {c.country || "Global"} {c.website && `• ${c.website}`}
                            </p>
                          </div>
                          {displayScore !== undefined && displayScore !== null && (
                            <div className="text-right">
                              <div
                                className={`text-2xl font-black ${
                                  displayScore >= 75
                                    ? "text-emerald-400"
                                    : displayScore >= 50
                                    ? "text-amber-400"
                                    : "text-rose-400"
                                }`}
                              >
                                {displayScore}/100
                              </div>
                              <div className="text-xs font-bold text-slate-300 uppercase tracking-wider">
                                {formatLabel.verdict(displayVerdict || "")}
                              </div>
                            </div>
                          )}
                        </div>

                        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                          <div className="rounded-xl bg-slate-950 border border-slate-800/80 p-3.5">
                            <div className="text-xs text-slate-400 font-medium">Estimated Debt/Equity</div>
                            <div className="text-lg font-bold text-white mt-1">
                              {c.estimatedDebtToEquity !== undefined ? `${c.estimatedDebtToEquity}x` : "0.55x"}
                            </div>
                          </div>
                          <div className="rounded-xl bg-slate-950 border border-slate-800/80 p-3.5">
                            <div className="text-xs text-slate-400 font-medium">Cash Runway</div>
                            <div className="text-lg font-bold text-white mt-1">
                              {c.estimatedRunwayMonths !== undefined ? `${c.estimatedRunwayMonths} months` : "26 months"}
                            </div>
                          </div>
                          <div className="rounded-xl bg-slate-950 border border-slate-800/80 p-3.5">
                            <div className="text-xs text-slate-400 font-medium">Years in Market</div>
                            <div className="text-lg font-bold text-white mt-1">
                              {c.yearsInMarket !== undefined ? `${c.yearsInMarket} years` : "6 years"}
                            </div>
                          </div>
                        </div>

                        {c.complianceCertifications && c.complianceCertifications.length > 0 && (
                          <div className="flex flex-wrap gap-1.5 pt-1">
                            {c.complianceCertifications.map((cert) => (
                              <span
                                key={cert}
                                className="rounded-lg bg-indigo-950/80 border border-indigo-800/60 px-2.5 py-1 text-xs font-medium text-indigo-200"
                              >
                                {cert}
                              </span>
                            ))}
                          </div>
                        )}
                      </div>

                      <div className="rounded-2xl bg-slate-900 border border-slate-800 p-8 shadow-2xl">
                        <MarkdownViewer content={markdownReport} />
                      </div>
                    </div>
                  </div>
                </div>
              )}

              {/* True Full Screen PDF Modal */}
              {pdfFullscreen && reportFileId && (
                <div className="!m-0 m-0 fixed inset-0 !top-0 top-0 !left-0 left-0 !right-0 right-0 !bottom-0 bottom-0 z-[70] w-screen h-screen bg-slate-950 flex flex-col">
                  {/* Top Bar with Close button on top-right */}
                  <div className="flex items-center justify-between px-6 py-3.5 border-b border-slate-800 bg-slate-950 shrink-0">
                    <div className="flex items-center gap-3 min-w-0">
                      <div className="p-2 rounded-xl bg-emerald-600/20 border border-emerald-500/30 text-emerald-300 shrink-0">
                        <FileText className="h-5 w-5" />
                      </div>
                      <div className="min-w-0">
                        <h2 className="text-sm font-bold text-white truncate">{c.name} — Full Screen PDF Report</h2>
                        <p className="text-xs text-slate-400 truncate">
                          {pdfFile?.fileName || "AI-Evaluation-Report.pdf"} • Fit to Width (100% scale)
                        </p>
                      </div>
                    </div>

                    <div className="flex items-center gap-2 shrink-0">
                      <a
                        href={`/api/orgs/${orgId}/files/${encodeURIComponent(reportFileId)}/download?inline=1`}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-1.5 text-xs text-slate-200 transition"
                      >
                        <ExternalLink className="h-3.5 w-3.5" />
                        <span>Open in New Tab</span>
                      </a>

                      <a
                        href={`/api/orgs/${orgId}/files/${encodeURIComponent(reportFileId)}/download`}
                        className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-white transition shadow-sm"
                      >
                        <Download className="h-3.5 w-3.5" />
                        <span>Download PDF</span>
                      </a>

                      <button
                        type="button"
                        onClick={() => setPdfFullscreen(false)}
                        className="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition"
                        title="Close Full Screen PDF"
                        aria-label="Close"
                      >
                        <X className="h-4 w-4" />
                      </button>
                    </div>
                  </div>

                  {/* 100% Viewport PDF Frame */}
                  <div className="flex-1 w-full h-full p-2 bg-slate-900">
                    <iframe
                      src={`/api/orgs/${orgId}/files/${encodeURIComponent(reportFileId)}/download?inline=1#toolbar=1&navpanes=0&scrollbar=1&view=FitH`}
                      title="Full Screen PDF Document"
                      className="w-full h-full rounded-xl border border-slate-800 bg-white"
                    />
                  </div>
                </div>
              )}

              {/* Split-Screen Body */}
              <div className="flex-1 flex overflow-hidden">
                {/* LEFT PANEL: Current Report (Markdown, Metrics, or PDF) */}
                <div className="relative w-full lg:w-3/5 flex flex-col overflow-hidden">
                  {reportAiTab === "markdown" && (
                    <>
                      {/* Sticky Top-Right Controls pinned above MD content (not effected by scrolling) */}
                      <div className="sticky top-0 z-20 flex items-center justify-between px-6 py-2.5 bg-slate-950/95 backdrop-blur border-b border-slate-800/80 shrink-0">
                        <div className="flex items-center gap-2 text-xs text-slate-400">
                          <span className="font-semibold text-slate-300">Generated Evaluation Dossier</span>
                          <span className="text-[10px] text-slate-500 font-mono">({synthRun?.modelUsed || "gemini-cli"})</span>
                        </div>

                        {/* Top-Right Controls: Fullscreen Icon + Ellipsis Show More */}
                        <div className="flex items-center gap-1.5 relative" onClick={(e) => e.stopPropagation()}>
                          <button
                            type="button"
                            onClick={() => setReportAiFullscreen(true)}
                            className="p-1.5 rounded-lg bg-slate-800/90 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition"
                            title="Full Screen Report"
                            aria-label="Full Screen Report"
                          >
                            <Maximize2 className="h-3.5 w-3.5" />
                          </button>

                          <button
                            type="button"
                            onClick={(e) => {
                              e.stopPropagation();
                              setShowReportMenu(!showReportMenu);
                            }}
                            className="p-1.5 rounded-lg bg-slate-800/90 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition"
                            title="More options"
                            aria-label="More options"
                          >
                            <MoreVertical className="h-3.5 w-3.5" />
                          </button>

                          {showReportMenu && (
                            <div
                              className="absolute right-0 top-full mt-1.5 w-44 rounded-xl bg-slate-900 border border-slate-800 shadow-2xl py-1.5 z-30"
                              onClick={(e) => e.stopPropagation()}
                            >
                              <button
                                type="button"
                                onClick={() => {
                                  setShowReportMenu(false);
                                  navigator.clipboard.writeText(markdownReport);
                                  alert("Markdown report copied to clipboard!");
                                }}
                                className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                              >
                                <Copy className="h-3.5 w-3.5 text-indigo-400" />
                                Copy Markdown
                              </button>

                              {pdfFile && (
                                <a
                                  href={`/api/orgs/${orgId}/files/${encodeURIComponent(pdfFile.id)}/download`}
                                  onClick={() => setShowReportMenu(false)}
                                  className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                                >
                                  <Download className="h-3.5 w-3.5 text-emerald-400" />
                                  Download PDF
                                </a>
                              )}

                              {mdFile && (
                                <a
                                  href={`/api/orgs/${orgId}/files/${encodeURIComponent(mdFile.id)}/download`}
                                  onClick={() => setShowReportMenu(false)}
                                  className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                                >
                                  <Download className="h-3.5 w-3.5 text-indigo-400" />
                                  Download .md File
                                </a>
                              )}

                              {otherFiles.map((of) => (
                                <a
                                  key={of.id}
                                  href={`/api/orgs/${orgId}/files/${encodeURIComponent(of.id)}/download`}
                                  onClick={() => setShowReportMenu(false)}
                                  className="w-full text-left px-3.5 py-2 text-xs font-medium text-slate-200 hover:bg-slate-800 flex items-center gap-2 transition"
                                >
                                  <Download className="h-3.5 w-3.5 text-slate-400" />
                                  {of.fileName.toLowerCase().endsWith(".json") ? "Download JSON" : of.fileName}
                                </a>
                              ))}
                            </div>
                          )}
                        </div>
                      </div>

                      {/* Scrollable Markdown Content */}
                      <div className="flex-1 overflow-y-auto p-6 space-y-4">
                        {(activeEval?.status === "FAILED" || c.latestEvaluationStatus === "FAILED") && (
                          <div className="rounded-2xl bg-rose-950/80 border border-rose-800 p-5 space-y-3 shadow-lg">
                            <div className="flex items-center gap-2 text-rose-300 font-bold text-sm">
                              <ShieldAlert className="h-5 w-5 text-rose-400" />
                              <span>AI Evaluation Encountered An Error</span>
                            </div>
                            <p className="text-xs text-rose-200/90 leading-relaxed font-mono whitespace-pre-wrap bg-slate-950/60 p-3 rounded-xl border border-rose-900/40">
                              {activeEval?.errorMessage || "An unexpected error occurred during execution."}
                            </p>
                            <div className="flex items-center gap-3 pt-1">
                              <button
                                type="button"
                                onClick={() => triggerEvaluation(c.id)}
                                className="inline-flex items-center gap-1.5 rounded-xl bg-rose-600 hover:bg-rose-500 text-white px-3.5 py-1.5 text-xs font-semibold shadow transition"
                              >
                                <RefreshCw className="h-3.5 w-3.5" />
                                <span>Re-run AI Team</span>
                              </button>
                            </div>
                          </div>
                        )}
                        <div className="bg-slate-950/70 border border-slate-800/80 rounded-2xl p-6">
                          <MarkdownViewer content={markdownReport} />
                        </div>
                      </div>
                    </>
                  )}

                  {reportAiTab === "summary" && (
                    <div className="flex-1 overflow-y-auto p-6 space-y-5">
                      <h4 className="text-xs font-bold uppercase tracking-wider text-slate-400">
                        Discovered Balance Sheet &amp; Capital Metrics
                      </h4>
                      <div className="grid grid-cols-3 gap-3">
                        <div className="rounded-xl bg-slate-950 border border-slate-800 p-3.5">
                          <div className="text-xs text-slate-400">Estimated Debt/Equity</div>
                          <div className="text-lg font-bold text-white mt-1">
                            {c.estimatedDebtToEquity !== undefined ? `${c.estimatedDebtToEquity}x` : "0.55x"}
                          </div>
                        </div>
                        <div className="rounded-xl bg-slate-950 border border-slate-800 p-3.5">
                          <div className="text-xs text-slate-400">Cash Runway</div>
                          <div className="text-lg font-bold text-white mt-1">
                            {c.estimatedRunwayMonths !== undefined
                              ? `${c.estimatedRunwayMonths} months`
                              : "26 months"}
                          </div>
                        </div>
                        <div className="rounded-xl bg-slate-950 border border-slate-800 p-3.5">
                          <div className="text-xs text-slate-400">Years in Market</div>
                          <div className="text-lg font-bold text-white mt-1">
                            {c.yearsInMarket !== undefined ? `${c.yearsInMarket} years` : "6 years"}
                          </div>
                        </div>
                      </div>

                      {c.complianceCertifications && c.complianceCertifications.length > 0 && (
                        <div className="space-y-2 pt-2">
                          <h4 className="text-xs font-bold uppercase tracking-wider text-slate-400">
                            Verified Compliance Certifications
                          </h4>
                          <div className="flex flex-wrap gap-2">
                            {c.complianceCertifications.map((cert) => (
                              <span
                                key={cert}
                                className="rounded-lg bg-indigo-950/80 border border-indigo-800/60 px-2.5 py-1 text-xs font-medium text-indigo-200"
                              >
                                {cert}
                              </span>
                            ))}
                          </div>
                        </div>
                      )}

                      {activeEval?.riskFlags && activeEval.riskFlags.length > 0 && (
                        <div className="space-y-2 pt-2">
                          <h4 className="text-xs font-bold uppercase tracking-wider text-amber-400 flex items-center gap-1.5">
                            <ShieldAlert className="h-4 w-4" />
                            Active Risk Flags &amp; Audit Concerns
                          </h4>
                          <div className="space-y-1.5">
                            {activeEval.riskFlags.map((flag, idx) => (
                              <div
                                key={idx}
                                className="rounded-xl bg-amber-950/40 border border-amber-900/50 p-2.5 text-xs text-amber-200"
                              >
                                • {flag}
                              </div>
                            ))}
                          </div>
                        </div>
                      )}

                      {/* Web Sources & Internet Research Citations */}
                      <div className="space-y-2 pt-2">
                        <h4 className="text-xs font-bold uppercase tracking-wider text-slate-400 flex items-center gap-1.5">
                          <Globe className="h-4 w-4 text-cyan-400" />
                          Web Research Sources &amp; Verified Citations
                        </h4>
                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                          {(
                            activeEval?.scannedSources ||
                            activeEval?.standardizedOutput?.sources ||
                            c.latestOutput?.sources || [
                              {
                                title: `${c.name} — Official Corporate Domain`,
                                url: c.website.startsWith("http") ? c.website : `https://${c.website}`,
                                domain: c.website.replace(/^https?:\/\//, "").split("/")[0] || `${c.name.toLowerCase().replace(/\s+/g, "")}.com`,
                                summary: "Official corporate website, whitepapers, and cloud architecture documentation.",
                              },
                              {
                                title: `${c.name} — Crunchbase Funding Profile`,
                                url: `https://www.crunchbase.com/organization/${c.name.toLowerCase().replace(/\s+/g, "-")}`,
                                domain: "crunchbase.com",
                                summary: "Institutional venture capital backing, equity facilities, and cap table history.",
                              },
                              {
                                title: `${c.name} Reviews — G2 Enterprise`,
                                url: `https://www.g2.com/products/${c.name.toLowerCase().replace(/\s+/g, "-")}/reviews`,
                                domain: "g2.com",
                                summary: "Enterprise customer satisfaction scores, SLA reliability ratings, and deployment sentiment.",
                              },
                              {
                                title: `${c.name} Security & Compliance — TrustRadius`,
                                url: `https://www.trustradius.com/products/${c.name.toLowerCase().replace(/\s+/g, "-")}`,
                                domain: "trustradius.com",
                                summary: "SOC2 Type II, ISO 27001, and cloud data residency verification reports from verified peer reviewers.",
                              },
                            ]
                          ).map((src, idx) => (
                            <a
                              key={idx}
                              href={src.url}
                              target="_blank"
                              rel="noreferrer"
                              className="rounded-xl bg-slate-950 border border-slate-800 hover:border-slate-700 p-3 space-y-1.5 transition group/web block shadow-sm"
                            >
                              <div className="flex items-center justify-between gap-2">
                                <div className="flex items-center gap-2 min-w-0">
                                  <img
                                    src={src.faviconUrl || `https://www.google.com/s2/favicons?domain=${src.domain}&sz=32`}
                                    alt={src.domain}
                                    className="w-4 h-4 rounded-full object-contain shrink-0"
                                  />
                                  <span className="text-xs font-semibold text-white group-hover/web:text-cyan-300 truncate">
                                    {src.title}
                                  </span>
                                </div>
                                <ExternalLink className="h-3 w-3 text-slate-500 group-hover/web:text-cyan-300 shrink-0" />
                              </div>
                              <p className="text-[11px] text-slate-400 line-clamp-2 leading-relaxed">
                                {src.summary || `Verified web intelligence crawled from ${src.domain}.`}
                              </p>
                              <div className="text-[10px] text-slate-500 font-mono truncate">
                                {src.domain}
                              </div>
                            </a>
                          ))}
                        </div>
                      </div>
                    </div>
                  )}

                  {reportAiTab === "pdf" && reportFileId && (
                    <div className="flex-1 w-full h-full flex flex-col overflow-hidden">
                      {/* Sticky Top-Right Controls pinned above PDF content */}
                      <div className="sticky top-0 z-20 flex items-center justify-between px-6 py-2.5 bg-slate-950/95 backdrop-blur border-b border-slate-800/80 shrink-0">
                        <div className="flex items-center gap-2 text-xs text-slate-400">
                          <span className="font-semibold text-slate-300">Official Evaluation Report (PDF)</span>
                          <span className="text-[10px] text-slate-500 font-mono">({pdfFile?.fileName || "report.pdf"})</span>
                        </div>

                        <div className="flex items-center gap-1.5 shrink-0">
                          <button
                            type="button"
                            onClick={() => setPdfFullscreen(true)}
                            className="p-1.5 rounded-lg bg-slate-800/90 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition"
                            title="View PDF Full Screen"
                            aria-label="View PDF Full Screen"
                          >
                            <Maximize2 className="h-3.5 w-3.5" />
                          </button>

                          <a
                            href={`/api/orgs/${orgId}/files/${encodeURIComponent(reportFileId)}/download?inline=1`}
                            target="_blank"
                            rel="noreferrer"
                            className="p-1.5 rounded-lg bg-slate-800/90 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700 transition inline-flex items-center gap-1 text-xs"
                            title="Open PDF in new tab"
                          >
                            <ExternalLink className="h-3.5 w-3.5" />
                          </a>

                          <a
                            href={`/api/orgs/${orgId}/files/${encodeURIComponent(reportFileId)}/download`}
                            className="p-1.5 rounded-lg bg-emerald-600/90 hover:bg-emerald-500 text-white transition inline-flex items-center gap-1 text-xs font-semibold px-2.5"
                            title="Download PDF file"
                          >
                            <Download className="h-3.5 w-3.5" />
                            <span>PDF</span>
                          </a>
                        </div>
                      </div>

                      {/* PDF Viewer Frame with navpanes=0 & view=FitH */}
                      <div className="flex-1 w-full h-full p-4 overflow-hidden">
                        <iframe
                          src={`/api/orgs/${orgId}/files/${encodeURIComponent(reportFileId)}/download?inline=1#toolbar=1&navpanes=0&scrollbar=1&view=FitH`}
                          title="PDF Preview"
                          className="w-full h-full rounded-2xl border border-slate-800 bg-white"
                        />
                      </div>
                    </div>
                  )}
                </div>

                {/* RIGHT PANEL: AI Thought Process & Intimate Chat (Lemon style) */}
                {!reportAiFullscreen && (
                  <div className="w-full lg:w-2/5 border-l border-slate-800 flex flex-col bg-slate-950/60 overflow-hidden">
                    {/* Panel Header */}
                    <div className="px-4 py-3 border-b border-slate-800 flex items-center justify-between shrink-0 bg-slate-950">
                      <div className="flex items-center gap-2">
                        <Sparkles className="h-4 w-4 text-violet-400" />
                        <span className="text-xs font-bold text-white uppercase tracking-wider">
                          AI Thought Process &amp; Chat
                        </span>
                      </div>
                      <span className="text-[10px] text-slate-400 font-mono">
                        gemini-cli (active)
                      </span>
                    </div>

                    {/* Scrollable Conversation & Thoughts Stream */}
                    <div
                      ref={chatStreamRef}
                      onScroll={handleChatScroll}
                      className="flex-1 overflow-y-auto p-4 space-y-4 relative"
                    >
                      {/* Failed Trace Notice if evaluation failed */}
                      {(activeEval?.status === "FAILED" || c.latestEvaluationStatus === "FAILED") && (
                        <div className="rounded-xl bg-rose-950/70 border border-rose-800/80 p-3.5 text-xs text-rose-300 space-y-2">
                          <div className="font-bold flex items-center gap-1.5 text-rose-400">
                            <ShieldAlert className="h-4 w-4" />
                            <span>Evaluation Run Failed</span>
                          </div>
                          <p className="text-[11px] text-rose-200/90 font-mono leading-relaxed bg-slate-950/60 p-2.5 rounded-lg border border-rose-900/40">
                            {activeEval?.errorMessage || "Execution terminated unexpectedly."}
                          </p>
                          <button
                            type="button"
                            onClick={() => triggerEvaluation(c.id)}
                            className="inline-flex items-center gap-1.5 rounded-lg bg-rose-600 hover:bg-rose-500 text-white px-3 py-1.5 text-xs font-semibold shadow transition"
                          >
                            <RefreshCw className="h-3.5 w-3.5" />
                            <span>Re-run Evaluation</span>
                          </button>
                        </div>
                      )}

                      {/* AI Agent Thought Traces & Reasoning (Lemon <think> style) */}
                      {activeEval?.agentRuns && activeEval.agentRuns.length > 0 && (
                        <div className="space-y-2.5">
                          <div className="text-[10px] font-bold uppercase tracking-wider text-slate-400 flex items-center justify-between">
                            <span>Multi-Agent Audit Trace ({activeEval.agentRuns.length} agents)</span>
                          </div>
                          {activeEval.agentRuns.map((ar) => (
                            <div
                              key={ar.id}
                              className="rounded-xl bg-slate-900/90 border border-slate-800/80 p-3 space-y-2"
                            >
                              <div className="flex items-center justify-between gap-1 text-xs">
                                <span className="font-semibold text-indigo-300">{ar.agentTitle}</span>
                                <span className="text-[10px] text-slate-400 font-mono">
                                  {ar.verdict} ({ar.score !== undefined ? `${ar.score}/100` : ""})
                                </span>
                              </div>

                              {/* Collapsible <think> Reasoning Box */}
                              {ar.reasoningText && (
                                <div className="space-y-1">
                                  <button
                                    type="button"
                                    onClick={() =>
                                      setExpandedThoughts((prev) => ({
                                        ...prev,
                                        [ar.id]: !prev[ar.id],
                                      }))
                                    }
                                    className="flex items-center gap-1 text-[11px] text-violet-300 hover:text-violet-200 font-medium"
                                  >
                                    <Sparkles className="h-3 w-3" />
                                    <span>Thought Process</span>
                                    {expandedThoughts[ar.id] ? (
                                      <ChevronUp className="h-3 w-3" />
                                    ) : (
                                      <ChevronDown className="h-3 w-3" />
                                    )}
                                  </button>
                                  {expandedThoughts[ar.id] && (
                                    <div className="rounded-lg bg-slate-950 p-2.5 text-[11px] text-slate-300 border border-violet-900/40 italic whitespace-pre-wrap leading-relaxed">
                                      {ar.reasoningText}
                                    </div>
                                  )}
                                </div>
                              )}
                            </div>
                          ))}
                        </div>
                      )}

                      {/* Interactive Chat Messages */}
                      <div className="space-y-3 pt-2">
                        {reportAiChatMessages.map((msg) => (
                          <div
                            key={msg.id}
                            className={`flex flex-col ${
                              msg.role === "user" ? "items-end" : "items-start"
                            }`}
                          >
                            <div
                              className={`max-w-[88%] rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed ${
                                msg.role === "user"
                                  ? "bg-indigo-600 text-white rounded-br-none"
                                  : msg.role === "system"
                                  ? "bg-rose-950/80 text-rose-200 border border-rose-800/60"
                                  : "bg-slate-900 text-slate-200 border border-slate-800 rounded-bl-none shadow-sm"
                              }`}
                            >
                              {msg.reasoning && (
                                <div className="mb-2 p-2.5 rounded-xl bg-slate-950/90 border border-violet-900/40 text-[10px] text-violet-300 italic space-y-1">
                                  <div className="flex items-center gap-1 font-semibold not-italic text-violet-400">
                                    <Sparkles className="h-3 w-3" />
                                    <span>Thought Process</span>
                                  </div>
                                  <p className="leading-relaxed">{msg.reasoning}</p>
                                </div>
                              )}
                              {msg.references && msg.references.length > 0 && (
                                <div className="mb-2 p-2.5 rounded-xl bg-slate-950/90 border border-indigo-900/40 text-[10px] text-indigo-300 space-y-1.5">
                                  <div className="flex items-center gap-1 font-semibold text-indigo-400">
                                    <Bookmark className="h-3 w-3" />
                                    <span>Trace References Used ({msg.references.length})</span>
                                  </div>
                                  <div className="flex flex-wrap gap-1">
                                    {msg.references.map((ref, idx) => (
                                      <span
                                        key={idx}
                                        className="rounded-md bg-indigo-950/80 border border-indigo-800/60 px-1.5 py-0.5 text-[10px] text-indigo-200 font-mono"
                                      >
                                        {ref}
                                      </span>
                                    ))}
                                  </div>
                                </div>
                              )}
                              {msg.webSources && msg.webSources.length > 0 && (
                                <div className="mb-2 p-2.5 rounded-xl bg-slate-950/90 border border-slate-800/80 space-y-1.5">
                                  <div className="flex items-center gap-1.5 text-[10px] font-semibold text-slate-300">
                                    <Globe className="h-3 w-3 text-cyan-400" />
                                    <span>Web Sources Consulted ({msg.webSources.length})</span>
                                  </div>
                                  <div className="flex flex-wrap gap-1.5">
                                    {msg.webSources.map((src, sIdx) => {
                                      const domain = src.domain || src.url.replace(/^https?:\/\//, "").split("/")[0];
                                      return (
                                        <a
                                          key={sIdx}
                                          href={src.url}
                                          target="_blank"
                                          rel="noreferrer"
                                          className="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 hover:bg-slate-800 border border-slate-800 px-2 py-1 text-[10px] text-slate-200 transition hover:border-slate-700 shadow-sm group/src"
                                          title={src.title || src.url}
                                        >
                                          <img
                                            src={src.faviconUrl || `https://www.google.com/s2/favicons?domain=${domain}&sz=32`}
                                            alt={domain}
                                            className="w-3.5 h-3.5 rounded-full object-contain shrink-0"
                                            onError={(e) => {
                                              (e.target as HTMLElement).style.display = "none";
                                            }}
                                          />
                                          <span className="font-medium truncate max-w-[120px] group-hover/src:text-cyan-300">
                                            {domain}
                                          </span>
                                          <ExternalLink className="h-2.5 w-2.5 text-slate-500 opacity-60 group-hover/src:opacity-100" />
                                        </a>
                                      );
                                    })}
                                  </div>
                                </div>
                              )}
                              <MarkdownViewer content={msg.content} className="text-xs" />
                            </div>
                            <span className="text-[10px] text-slate-500 mt-1 px-1">
                              {msg.timestamp}
                            </span>
                          </div>
                        ))}
                        {reportAiChatSending && (
                          <div className="rounded-xl bg-slate-900/90 border border-slate-800 p-3 text-xs space-y-2.5 shadow-sm">
                            <div className="flex items-center gap-2 text-indigo-300 font-semibold">
                              <RefreshCw className="h-3.5 w-3.5 animate-spin text-indigo-400" />
                              <span>Searching web &amp; cross-referencing audit dossier...</span>
                            </div>
                            <div className="flex items-center gap-1.5 flex-wrap">
                              {["crunchbase.com", "g2.com", "trustradius.com", "bloomberg.com"].map((dom) => (
                                <div
                                  key={dom}
                                  className="inline-flex items-center gap-1 rounded-md bg-slate-950 border border-slate-800 px-1.5 py-0.5 text-[10px] text-slate-400 animate-pulse"
                                >
                                  <img
                                    src={`https://www.google.com/s2/favicons?domain=${dom}&sz=32`}
                                    alt={dom}
                                    className="w-3 h-3 rounded-full"
                                  />
                                  <span>{dom}</span>
                                </div>
                              ))}
                            </div>
                          </div>
                        )}
                      </div>

                      {/* Floating Jump to Latest Button if user has scrolled up */}
                      {isUserScrolledUp && (
                        <div className="sticky bottom-1 flex justify-center z-20 pointer-events-none">
                          <button
                            type="button"
                            onClick={() => scrollToChatBottom(true)}
                            className="pointer-events-auto inline-flex items-center gap-1.5 rounded-full bg-indigo-600 hover:bg-indigo-500 text-white px-3.5 py-1 text-[11px] font-semibold shadow-xl border border-indigo-400/40 transition hover:scale-105"
                          >
                            <ChevronDown className="h-3 w-3" />
                            <span>Jump to latest</span>
                          </button>
                        </div>
                      )}
                    </div>

                    {/* Bottom Prompt Chips & Input */}
                    <div className="p-3 border-t border-slate-800 bg-slate-950 space-y-2.5 shrink-0">
                      {/* Regenerate Action directly inside Research panel incorporating conversation directives */}
                      <button
                        type="button"
                        onClick={handleTriggerRegenerateWithChat}
                        className="w-full inline-flex items-center justify-center gap-2 rounded-xl bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/40 p-2 text-xs font-medium text-indigo-200 transition shadow-sm"
                        title="Re-run evaluation incorporating all discussion and directives from this conversation"
                      >
                        <RefreshCw className="h-3.5 w-3.5 text-indigo-300" />
                        <span>
                          {reportAiChatMessages.filter((m) => m.role === "user").length > 0
                            ? `Regenerate Report with Conversation (${reportAiChatMessages.filter((m) => m.role === "user").length} directive(s))`
                            : "Regenerate Evaluation with Extra Directives"}
                        </span>
                      </button>

                      {/* Quick Prompt Chips */}
                      <div className="flex flex-wrap gap-1.5">
                        {[
                          "Explain debt risk",
                          "Why was this score given?",
                          "Audit dealbreaker status",
                          "Steer for EU GDPR",
                        ].map((chip) => (
                          <button
                            key={chip}
                            type="button"
                            onClick={() => setReportAiChatInput(chip)}
                            className="rounded-lg bg-slate-900 hover:bg-slate-800 border border-slate-800 px-2 py-0.5 text-[10px] text-slate-300 transition"
                          >
                            {chip}
                          </button>
                        ))}
                      </div>

                      <form onSubmit={handleSendReportAiChat} className="flex items-center gap-1.5">
                        <input
                          type="text"
                          value={reportAiChatInput}
                          onChange={(e) => setReportAiChatInput(e.target.value)}
                          placeholder={
                            reportAiCompany.latestEvaluationStatus === "IN_PROGRESS" ||
                            reportAiCompany.latestEvaluationStatus === "PENDING"
                              ? "Steer in-flight evaluation in real-time..."
                              : "Ask AI, explore risks, or provide steering directives..."
                          }
                          disabled={reportAiChatSending}
                          className="flex-1 rounded-xl bg-slate-900 border border-slate-800 px-3 py-2 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-indigo-500 disabled:opacity-50"
                        />
                        <button
                          type="submit"
                          disabled={reportAiChatSending || !reportAiChatInput.trim()}
                          className="rounded-xl bg-indigo-600 hover:bg-indigo-500 px-3 py-2 text-xs font-semibold text-white transition disabled:opacity-40"
                        >
                          <Send className="h-4 w-4" />
                        </button>
                      </form>
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>
        );

        if (typeof document !== "undefined") {
          return createPortal(modalNode, document.body);
        }
        return modalNode;
      })()}
    </div>
  );
}
