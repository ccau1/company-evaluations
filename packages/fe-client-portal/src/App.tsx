import React, { useState } from "react";
import {
  ArrowRight,
  CheckCircle2,
  Download,
  Eye,
  FileText,
  KeyRound,
  Lock,
  ShieldCheck,
  X,
} from "lucide-react";
import { ThemeProvider, ThemeSwitcher } from "./theme";
import type { PublicShareMetadata, SharedFile, SharePortalSSRState, UnlockedShareRoom } from "./types";

const PORTAL_LABELS: Record<string, string> = {
  DRAFT: "Draft",
  ACTIVE: "Active",
  EVALUATING: "AI Evaluating",
  SHORTLISTING: "Shortlisting",
  PROCURING: "Procuring",
  COMPLETED: "Completed",
  ARCHIVED: "Archived",
  IDENTIFIED: "Identified",
  ELIGIBLE: "Eligible",
  SHORTLISTED: "Shortlisted",
  DUE_DILIGENCE: "Due Diligence",
  NEGOTIATION: "Negotiation",
  PROCURED: "Procured",
  REJECTED: "Not Recommended",
  RECOMMENDED: "Recommended",
  CONDITIONAL: "Conditional",
  BRIEF: "Procurement Brief",
  EVALUATION_DOSSIER: "AI Evaluation Dossier",
  NOTE_ATTACHMENT: "Note Attachment",
  COMPLIANCE_EVIDENCE: "Compliance Evidence",
  CONTRACT_DOC: "Contract Document",
};

function prettyLabel(raw?: string): string {
  if (!raw) return "—";
  return (
    PORTAL_LABELS[raw] ||
    raw
      .replace(/[_-]+/g, " ")
      .toLowerCase()
      .replace(/\b\w/g, (ch) => ch.toUpperCase())
  );
}

export function App({ initialState }: { initialState: SharePortalSSRState }) {
  return (
    <ThemeProvider initialTheme={initialState.theme}>
      <ClientPortalShell initialState={initialState} />
    </ThemeProvider>
  );
}

function ClientPortalShell({ initialState }: { initialState: SharePortalSSRState }) {
  const [tokenInput, setTokenInput] = useState(initialState.token || "demo-northstar-2026");
  const [activeToken, setActiveToken] = useState(initialState.token);
  const [metadata, setMetadata] = useState<PublicShareMetadata | null>(initialState.metadata);
  const [unlocked, setUnlocked] = useState(initialState.unlocked);
  const [room, setRoom] = useState<UnlockedShareRoom | null>(initialState.room);
  const [notFound, setNotFound] = useState(initialState.notFound);

  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [previewFile, setPreviewFile] = useState<{ file: SharedFile; text?: string; isPdf?: boolean } | null>(null);

  async function lookupShareToken(e: React.FormEvent) {
    e.preventDefault();
    const tok = tokenInput.trim().replace(/^.*\/s\//, "");
    if (!tok) return;
    setError("");
    setLoading(true);
    try {
      const res = await fetch(`/api/public/shares/${encodeURIComponent(tok)}`, { credentials: "include" });
      if (!res.ok) {
        setNotFound(true);
        setMetadata(null);
        return;
      }
      const data = await res.json();
      if (typeof window !== "undefined") {
        window.history.pushState({}, "", `/s/${encodeURIComponent(tok)}`);
      }
      setActiveToken(tok);
      setNotFound(false);
      setMetadata(data.metadata);
      setUnlocked(data.unlocked);
      setRoom(data.room || null);
    } catch (err: any) {
      setError(err.message || "Unable to reach data room");
    } finally {
      setLoading(false);
    }
  }

  async function handleUnlock(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await fetch(`/api/public/shares/${encodeURIComponent(activeToken)}/unlock`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ password }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data?.error || "Invalid password");
      }
      setUnlocked(true);
      setRoom(data.room);
    } catch (err: any) {
      setError(err.message || "Failed to unlock share link");
    } finally {
      setLoading(false);
    }
  }

  async function openPreview(file: SharedFile) {
    const isPdf = file.mimeType === "application/pdf" || file.fileName.toLowerCase().endsWith(".pdf");
    if (isPdf) {
      setPreviewFile({ file, isPdf: true });
      return;
    }
    try {
      const res = await fetch(
        `/api/public/shares/${encodeURIComponent(activeToken)}/files/${encodeURIComponent(file.id)}/download?inline=1`,
        { credentials: "include" }
      );
      if (!res.ok) throw new Error("Preview unavailable");
      const text = await res.text();
      setPreviewFile({ file, text });
    } catch (err: any) {
      setError(err.message);
    }
  }

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col">
      {/* Top Executive Header */}
      <header className="border-b border-slate-800/80 bg-slate-900/60 backdrop-blur px-6 py-4">
        <div className="max-w-6xl mx-auto flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="h-9 w-9 rounded-xl bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center text-emerald-300">
              <ShieldCheck className="h-5 w-5" />
            </div>
            <div>
              <div className="text-sm font-bold text-white tracking-tight">
                {metadata?.organizationName || "ProcureAI Client Data Room"}
              </div>
              <div className="text-[11px] text-slate-400">Encrypted External Procurement & Evaluation Portal</div>
            </div>
          </div>
          <div className="flex items-center gap-3">
            {activeToken && (
              <button
                onClick={() => {
                  setActiveToken("");
                  setMetadata(null);
                  setUnlocked(false);
                  setRoom(null);
                  if (typeof window !== "undefined") window.history.pushState({}, "", "/");
                }}
                className="text-xs text-slate-400 hover:text-white"
              >
                Switch Share Code
              </button>
            )}
            <ThemeSwitcher />
          </div>
        </div>
      </header>

      <main className="flex-1 max-w-6xl w-full mx-auto p-6 lg:p-10">
        {/* 1. Token Entry Landing */}
        {!activeToken && (
          <div className="max-w-md mx-auto mt-14 rounded-2xl bg-slate-900/70 border border-slate-800 p-8 shadow-2xl space-y-5">
            <div className="space-y-1">
              <h1 className="text-xl font-bold text-white">Access Procurement Data Room</h1>
              <p className="text-xs text-slate-400 leading-relaxed">
                Enter the share link or room token provided by your procurement advisory manager.
              </p>
            </div>
            {notFound && (
              <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-3.5 py-2.5 text-xs text-rose-200">
                Share link not found. Please verify your token.
              </div>
            )}
            <form onSubmit={lookupShareToken} className="space-y-3">
              <input
                required
                value={tokenInput}
                onChange={(e) => setTokenInput(e.target.value)}
                placeholder="e.g. demo-northstar-2026"
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white font-mono"
              />
              <button
                type="submit"
                disabled={loading}
                className="w-full inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-white"
              >
                Continue to Password Gate <ArrowRight className="h-4 w-4" />
              </button>
            </form>
            <div className="text-[11px] text-slate-500 pt-2 border-t border-slate-800">
              Demo room token: <span className="font-mono text-slate-300">demo-northstar-2026</span> (password:{" "}
              <span className="font-mono text-slate-300">northstar</span>)
            </div>
          </div>
        )}

        {/* 2. Invalid / Not Found Share Token */}
        {activeToken && notFound && (
          <div className="max-w-md mx-auto mt-14 rounded-2xl bg-slate-900/70 border border-slate-800 p-8 text-center space-y-3">
            <h2 className="text-lg font-semibold text-white">Procurement Link Unavailable</h2>
            <p className="text-xs text-slate-400">This share link does not exist or has been removed.</p>
          </div>
        )}

        {/* 3. Password Unlock Gate (SSR Safe Metadata Only) */}
        {activeToken && metadata && !unlocked && (
          <div className="max-w-md mx-auto mt-12 rounded-2xl bg-slate-900/80 border border-slate-800 p-8 shadow-2xl space-y-5">
            <div className="flex items-center gap-3">
              <div className="h-11 w-11 rounded-xl bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-300">
                <Lock className="h-5 w-5" />
              </div>
              <div>
                <span className="text-[11px] font-mono text-indigo-300">{metadata.procurementCode}</span>
                <h1 className="text-lg font-bold text-white leading-snug">{metadata.procurementTitle}</h1>
              </div>
            </div>

            <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3.5 text-xs text-slate-400 space-y-1">
              <div>
                Data Room: <strong className="text-slate-200">{metadata.label}</strong>
              </div>
              <div>
                Prepared by: <strong className="text-slate-200">{metadata.organizationName}</strong>
              </div>
            </div>

            {metadata.revoked || metadata.expired ? (
              <div className="rounded-xl bg-rose-950/70 border border-rose-800 p-4 text-xs text-rose-200">
                This data room link has {metadata.revoked ? "been revoked" : "expired"}. Please request a fresh link from your client manager.
              </div>
            ) : (
              <form onSubmit={handleUnlock} className="space-y-4">
                {error && (
                  <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-3.5 py-2.5 text-xs text-rose-200">
                    {error}
                  </div>
                )}
                <div>
                  <label className="block text-xs font-medium text-slate-300 mb-1.5">Enter Data Room Password</label>
                  <input
                    required
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder="••••••••"
                    className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3.5 py-2.5 text-sm text-white focus:border-emerald-500 focus:outline-none"
                  />
                </div>
                <button
                  type="submit"
                  disabled={loading}
                  className="w-full inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-white shadow-lg shadow-emerald-600/20 transition"
                >
                  <KeyRound className="h-4 w-4" />
                  {loading ? "Verifying..." : "Unlock Procurement Files"}
                </button>
              </form>
            )}
          </div>
        )}

        {/* 4. Unlocked Executive Data Room */}
        {unlocked && room && (
          <div className="space-y-8">
            <div className="rounded-2xl bg-gradient-to-br from-slate-900 via-slate-900 to-indigo-950/40 border border-slate-800 p-7 space-y-4">
              <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-mono text-emerald-300 bg-emerald-500/10 border border-emerald-500/30 px-2.5 py-0.5 rounded-md">
                      {room.metadata.procurementCode}
                    </span>
                    <span className="text-xs rounded-full bg-indigo-500/15 border border-indigo-500/30 px-2.5 py-0.5 text-indigo-300">
                      {prettyLabel(room.status)}
                    </span>
                  </div>
                  <h1 className="text-2xl lg:text-3xl font-bold text-white mt-2">{room.metadata.procurementTitle}</h1>
                  <div className="text-xs text-slate-400 mt-1">
                    Client: <strong className="text-slate-200">{room.clientName}</strong> • Budget:{" "}
                    <strong className="text-slate-200">{room.budgetRangeUsd || "TBD"}</strong> • Target Completion:{" "}
                    <strong className="text-slate-200">{room.targetCompletionDate || "TBD"}</strong>
                  </div>
                </div>
                <div className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-950/70 border border-emerald-800/60 px-3 py-1.5 text-xs text-emerald-300">
                  <CheckCircle2 className="h-4 w-4" /> Verified Client Access
                </div>
              </div>

              {room.clientExpectations && (
                <div className="rounded-xl bg-slate-950/70 border border-slate-800/90 p-4 text-xs text-slate-300 leading-relaxed">
                  <strong className="text-indigo-300 block mb-1">Recorded Client Mandate & Expectations</strong>
                  {room.clientExpectations}
                </div>
              )}
            </div>

            {/* Candidate Companies Scorecard & Stage Progress (if shared) */}
            {room.companies && room.companies.length > 0 && (
              <div className="space-y-3">
                <h2 className="text-base font-semibold text-white">Evaluated Vendors & Procurement Stage Tracker</h2>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                  {room.companies.map((c) => {
                    const std = c.standardizedOutput;
                    const displayScore = std?.total_score ?? c.score;
                    return (
                      <div key={c.id} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-5 flex flex-col justify-between space-y-3">
                        <div className="space-y-3">
                          <div className="flex items-start justify-between gap-2">
                            <div>
                              <div className="text-base font-semibold text-white">{c.name}</div>
                              <div className="text-xs text-slate-400">{c.sectorName || "Vendor"}</div>
                            </div>
                            {displayScore !== undefined && (
                              <div className="text-right shrink-0">
                                <div className="text-lg font-bold text-emerald-400">{displayScore}/100</div>
                                <div className="text-[11px] font-semibold text-slate-300">{prettyLabel(c.verdict)}</div>
                              </div>
                            )}
                          </div>
                          {std?.stats && std.stats.length > 0 && (
                            <div className="grid grid-cols-3 gap-2 text-[11px]">
                              {std.stats.map((st, idx) => (
                                <div key={idx} className="rounded-lg bg-slate-950/80 border border-slate-800 p-2 min-w-0">
                                  <div className="text-slate-500 truncate">{st.label}</div>
                                  <div className="text-slate-200 font-semibold truncate">{st.stat}</div>
                                </div>
                              ))}
                            </div>
                          )}
                          {std?.labels && std.labels.length > 0 && (
                            <div className="flex flex-wrap gap-1.5">
                              {std.labels.map((lbl, idx) => (
                                <span
                                  key={idx}
                                  className="text-[10px] rounded-md bg-indigo-950/80 border border-indigo-800/50 px-2 py-0.5 text-indigo-200"
                                >
                                  {lbl}
                                </span>
                              ))}
                            </div>
                          )}
                          {std?.synopsis && <p className="text-xs text-slate-400 line-clamp-2">{std.synopsis}</p>}
                        </div>
                        <div className="flex items-center justify-between pt-2 border-t border-slate-800/80 text-xs">
                          <span className="rounded-md bg-indigo-950 border border-indigo-800/60 px-2 py-0.5 text-indigo-200">
                            Stage: {prettyLabel(c.stage)}
                          </span>
                          {c.eligibleForNextStep && (
                            <span className="text-emerald-300 font-medium">Eligible Next Step</span>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}

            {/* Shared Procurement Files & AI Evaluation Dossiers */}
            <div className="space-y-3">
              <h2 className="text-base font-semibold text-white">
                Shared Procurement Documentation & AI Evaluation Dossiers ({room.files.length})
              </h2>
              {room.files.length === 0 ? (
                <div className="rounded-2xl bg-slate-900/50 border border-slate-800 p-8 text-center text-xs text-slate-400">
                  No files have been published to this data room yet.
                </div>
              ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  {room.files.map((f) => {
                    const isPreviewable =
                      f.mimeType === "application/pdf" ||
                      f.fileName.toLowerCase().endsWith(".pdf") ||
                      f.mimeType.startsWith("text/") ||
                      f.fileName.toLowerCase().endsWith(".md") ||
                      f.fileName.toLowerCase().endsWith(".json");
                    return (
                      <div key={f.id} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-4 flex items-center justify-between gap-4">
                        <div className="flex items-center gap-3 min-w-0">
                          <div className="h-10 w-10 rounded-xl bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-300 shrink-0">
                            <FileText className="h-5 w-5" />
                          </div>
                          <div className="min-w-0">
                            <div className="text-sm font-semibold text-white truncate">{f.fileName}</div>
                            <div className="text-[11px] text-slate-400">
                              {prettyLabel(f.category)} • {(f.sizeBytes / 1024).toFixed(1)} KB
                            </div>
                          </div>
                        </div>

                        {room.metadata.allowDownload && (
                          <div className="flex items-center gap-2 shrink-0">
                            {isPreviewable && (
                              <button
                                onClick={() => openPreview(f)}
                                className="inline-flex items-center gap-1 rounded-xl bg-slate-800 hover:bg-slate-700 px-3 py-1.5 text-xs text-slate-200"
                              >
                                <Eye className="h-3.5 w-3.5" /> View
                              </button>
                            )}
                            <a
                              href={`/api/public/shares/${encodeURIComponent(activeToken)}/files/${encodeURIComponent(f.id)}/download`}
                              className="inline-flex items-center gap-1 rounded-xl bg-emerald-600/20 hover:bg-emerald-600/30 border border-emerald-500/40 px-3 py-1.5 text-xs font-medium text-emerald-200"
                            >
                              <Download className="h-3.5 w-3.5" /> Download
                            </a>
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </div>
        )}
      </main>

      {/* File & PDF Inline Preview Modal */}
      {previewFile && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="w-full max-w-5xl h-[88vh] rounded-2xl bg-slate-900 border border-slate-800 p-5 space-y-4 flex flex-col">
            <div className="flex items-center justify-between gap-3 border-b border-slate-800 pb-3">
              <div className="min-w-0">
                <h3 className="text-sm font-semibold text-white truncate">{previewFile.file.fileName}</h3>
                <div className="text-[11px] text-slate-400">{prettyLabel(previewFile.file.category)}</div>
              </div>
              <div className="flex items-center gap-2 shrink-0">
                <a
                  href={`/api/public/shares/${encodeURIComponent(activeToken)}/files/${encodeURIComponent(previewFile.file.id)}/download`}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 px-3.5 py-1.5 text-xs font-semibold text-white"
                >
                  <Download className="h-3.5 w-3.5" /> Download
                </a>
                <button onClick={() => setPreviewFile(null)} className="rounded-xl bg-slate-800 hover:bg-slate-700 p-1.5 text-slate-300">
                  <X className="h-4 w-4" />
                </button>
              </div>
            </div>
            {previewFile.isPdf ? (
              <iframe
                src={`/api/public/shares/${encodeURIComponent(activeToken)}/files/${encodeURIComponent(previewFile.file.id)}/download?inline=1`}
                title={previewFile.file.fileName}
                className="w-full flex-1 rounded-xl border border-slate-800 bg-white"
              />
            ) : (
              <pre className="flex-1 overflow-y-auto whitespace-pre-wrap font-sans text-xs text-slate-200 leading-relaxed bg-slate-950/80 rounded-xl p-4 border border-slate-800">
                {previewFile.text}
              </pre>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
