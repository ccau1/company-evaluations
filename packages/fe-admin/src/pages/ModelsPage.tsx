import React, { useEffect, useMemo, useState } from "react";
import { AlertCircle, Brain, CheckCircle2, Cpu, DollarSign, Play, Plus, Trash2, X, Zap } from "lucide-react";
import { apiRequest } from "../api/client";
import { formatLabel } from "../i18n";
import type { AgentTemplate, ModelConfig, ProviderDefinition } from "../types";

interface Props {
  orgId: string;
  can: (action: string) => boolean;
}

const BASE_AGENT_SLOTS = [
  { key: "default", label: "Organization Global Fallback" },
  { key: "jev_probability_gate", label: "Jev System-1 Probability Gatekeeper" },
  { key: "compliance_security", label: "Security & Compliance Researcher" },
  { key: "financial_health", label: "Financial Health & Debt Researcher" },
  { key: "market_backing", label: "Market & Technical Footprint Researcher" },
  { key: "red_team_auditor", label: "Red-Team Procurement Auditor" },
  { key: "lead_synthesizer", label: "Lead Procurement Coordinator" },
];

export function ModelsPage({ orgId, can }: Props) {
  const [providers, setProviders] = useState<ProviderDefinition[]>([]);
  const [models, setModels] = useState<ModelConfig[]>([]);
  const [agentTemplates, setAgentTemplates] = useState<AgentTemplate[]>([]);
  const [slotDefaults, setSlotDefaults] = useState<Record<string, string>>({});
  const [testResults, setTestResults] = useState<
    Record<string, { success: boolean; reply?: string; error?: string; durationMs: number }>
  >({});
  const [testingId, setTestingId] = useState("");
  const [editing, setEditing] = useState<Partial<ModelConfig> | null>(null);
  const [error, setError] = useState("");

  async function load() {
    const [res, bundle] = await Promise.all([
      apiRequest<{
        providers: ProviderDefinition[];
        models: ModelConfig[];
        slotDefaults: { slotKey: string; modelId: string }[];
      }>(`/api/orgs/${orgId}/models`, {}, orgId),
      apiRequest<{ agentTemplates?: AgentTemplate[] }>(`/api/orgs/${orgId}/rules-bundle`, {}, orgId).catch(() => ({
        agentTemplates: [],
      })),
    ]);
    setProviders(res.providers || []);
    setModels(res.models || []);
    setAgentTemplates(bundle.agentTemplates || []);
    const map: Record<string, string> = {};
    for (const d of res.slotDefaults || []) {
      map[d.slotKey] = d.modelId;
    }
    setSlotDefaults(map);
  }

  useEffect(() => {
    load();
  }, [orgId]);

  const routingSlots = useMemo(() => {
    const seen = new Set<string>();
    const list: { key: string; label: string }[] = [];
    for (const s of BASE_AGENT_SLOTS) {
      seen.add(s.key);
      list.push(s);
    }
    for (const ag of agentTemplates) {
      const slug = (ag.slug || "").trim();
      if (!slug || seen.has(slug) || slug === "lead_coordinator") continue;
      seen.add(slug);
      list.push({ key: slug, label: `${ag.name} (${formatLabel.archetype(ag.archetype)})` });
    }
    return list;
  }, [agentTemplates]);

  async function saveModel(e: React.FormEvent) {
    e.preventDefault();
    if (!editing) return;
    setError("");
    try {
      const isEdit = Boolean(editing.id);
      await apiRequest(
        isEdit ? `/api/orgs/${orgId}/models/${editing.id}` : `/api/orgs/${orgId}/models`,
        {
          method: isEdit ? "PUT" : "POST",
          body: JSON.stringify(editing),
        },
        orgId
      );
      setEditing(null);
      await load();
    } catch (err: any) {
      setError(err.message);
    }
  }

  async function testConnection(id: string) {
    setTestingId(id);
    try {
      const res = await apiRequest<{ success: boolean; durationMs: number; reply?: string; error?: string }>(
        `/api/orgs/${orgId}/models/${encodeURIComponent(id)}/test`,
        { method: "POST" },
        orgId
      );
      setTestResults((prev) => ({ ...prev, [id]: res }));
    } finally {
      setTestingId("");
    }
  }

  async function assignSlot(slotKey: string, modelId: string) {
    setSlotDefaults((prev) => ({ ...prev, [slotKey]: modelId }));
    await apiRequest(
      `/api/orgs/${orgId}/models/slot-defaults`,
      { method: "PUT", body: JSON.stringify({ slotKey, modelId }) },
      orgId
    );
  }

  async function deleteModel(id: string) {
    await apiRequest(`/api/orgs/${orgId}/models/${id}`, { method: "DELETE" }, orgId);
    await load();
  }

  function isDecisionModel(m: Partial<ModelConfig>): boolean {
    const p = providers.find((x) => x.id === m.provider);
    return (
      p?.category === "decision" ||
      m.provider === "builtin-jev" ||
      m.provider === "typesafe-jev" ||
      m.provider === "jev-compatible" ||
      m.costTier === "system1_probability"
    );
  }

  function costBadgeClass(tier?: string): string {
    switch (tier) {
      case "system1_probability":
        return "bg-cyan-950/80 border-cyan-700/70 text-cyan-300";
      case "fast_economy":
        return "bg-emerald-950/80 border-emerald-700/70 text-emerald-300";
      case "deep_thinking":
        return "bg-amber-950/80 border-amber-700/70 text-amber-300";
      default:
        return "bg-slate-950 border-slate-700 text-slate-300";
    }
  }

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="max-w-3xl">
          <h1 className="text-2xl font-bold text-white tracking-tight">AI Models &amp; Cost / Thinking Optimization</h1>
          <p className="text-sm text-slate-400 mt-0.5">
            Mix sub-cent <strong className="text-cyan-300">System-1 Probability Gatekeepers (TypeSafe Jev)</strong>, fast economy researchers, and deep-thinking System-2 auditors &amp; coordinators across every agent slot.
          </p>
        </div>
        {can("eval:model:manage") && (
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "typesafe-jev-system1",
                  provider: "typesafe-jev",
                  modelId: "jev-latest",
                  baseUrl: "https://api.typesafe.ai/v1",
                  apiKey: "",
                  reasoningEffort: "none",
                  costTier: "system1_probability",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-cyan-950/80 hover:bg-cyan-900/80 border border-cyan-700/70 px-3 py-2 text-xs font-semibold text-cyan-200"
            >
              <Zap className="h-3.5 w-3.5 text-cyan-300" /> + TypeSafe Jev (System-1)
            </button>
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "gemini-2.5-flash",
                  provider: "gemini",
                  modelId: "gemini-2.5-flash",
                  baseUrl: "https://generativelanguage.googleapis.com/v1beta/openai",
                  apiKey: "",
                  reasoningEffort: "medium",
                  costTier: "fast_economy",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-sky-950/80 hover:bg-sky-900/80 border border-sky-700/70 px-3 py-2 text-xs font-semibold text-sky-200"
            >
              <Cpu className="h-3.5 w-3.5 text-sky-300" /> + Gemini (API / CLI)
            </button>
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "grok-2-latest",
                  provider: "grok",
                  modelId: "grok-2-latest",
                  baseUrl: "https://api.x.ai/v1",
                  apiKey: "",
                  reasoningEffort: "medium",
                  costTier: "balanced",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-violet-950/80 hover:bg-violet-900/80 border border-violet-700/70 px-3 py-2 text-xs font-semibold text-violet-200"
            >
              <Brain className="h-3.5 w-3.5 text-violet-300" /> + Grok (API / CLI)
            </button>
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "copilot-cli",
                  provider: "copilot-cli",
                  modelId: "auto",
                  apiKey: "",
                  reasoningEffort: "medium",
                  costTier: "balanced",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-2 text-xs font-medium text-purple-200"
            >
              <Cpu className="h-3.5 w-3.5 text-purple-300" /> + Copilot CLI
            </button>
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "gpt-4o-mini-researcher",
                  provider: "openai",
                  modelId: "gpt-4o-mini",
                  baseUrl: "https://api.openai.com/v1",
                  apiKey: "",
                  reasoningEffort: "low",
                  costTier: "fast_economy",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-2 text-xs font-medium text-emerald-200"
            >
              <DollarSign className="h-3.5 w-3.5 text-emerald-300" /> + Fast Economy LLM
            </button>
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "claude-3-7-deep-auditor",
                  provider: "anthropic",
                  modelId: "claude-3-7-sonnet-latest",
                  baseUrl: "https://api.anthropic.com/v1",
                  apiKey: "",
                  reasoningEffort: "high",
                  costTier: "deep_thinking",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3 py-2 text-xs font-medium text-amber-200"
            >
              <Brain className="h-3.5 w-3.5 text-amber-300" /> + Deep Thinking LLM
            </button>
            <button
              type="button"
              onClick={() =>
                setEditing({
                  name: "gpt-4o-procurement",
                  provider: "openai",
                  modelId: "gpt-4o",
                  baseUrl: "https://api.openai.com/v1",
                  apiKey: "",
                  reasoningEffort: "medium",
                  costTier: "balanced",
                  enabled: true,
                })
              }
              className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 px-3.5 py-2 text-xs font-semibold text-white"
            >
              <Plus className="h-4 w-4" /> Register Model
            </button>
          </div>
        )}
      </div>

      {error && (
        <div className="rounded-xl bg-rose-950/70 border border-rose-800 px-4 py-3 text-xs text-rose-200">{error}</div>
      )}

      {/* Per-Agent-Slot Resolution Defaults */}
      <div className="rounded-2xl bg-slate-900/70 border border-slate-800 p-6 space-y-4">
        <div>
          <h2 className="text-base font-semibold text-white">Per-Agent-Slot Default Model Routing</h2>
          <p className="text-xs text-slate-400 mt-0.5">
            Resolution cascade: <span className="text-slate-200">Procurement Slot Override</span> →{" "}
            <span className="text-slate-200">AI Team Slot Model</span> →{" "}
            <span className="text-slate-200">Agent Template Preferred Model</span> →{" "}
            <span className="text-slate-200">Org Slot Default (below)</span> →{" "}
            <span className="text-slate-200">Org Global Fallback</span> →{" "}
            <span className="text-slate-200">Built-in Engine</span>.
          </p>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
          {routingSlots.map((slot) => (
            <div key={slot.key} className="rounded-xl bg-slate-950/80 border border-slate-800 p-3.5">
              <label className="block text-xs font-medium text-slate-300 mb-1.5">{slot.label}</label>
              <select
                disabled={!can("eval:model:manage")}
                value={slotDefaults[slot.key] || ""}
                onChange={(e) => assignSlot(slot.key, e.target.value)}
                className="w-full rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
              >
                <option value="">Auto / Cascade Fallback</option>
                {models.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name} ({m.provider} • {formatLabel.costTier(m.costTier)})
                  </option>
                ))}
              </select>
            </div>
          ))}
        </div>
      </div>

      {/* Registered Models */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {models.map((m) => {
          const tr = testResults[m.id];
          const decision = isDecisionModel(m);
          return (
            <div key={m.id} className="rounded-2xl bg-slate-900/70 border border-slate-800 p-5 space-y-3">
              <div className="flex items-start justify-between gap-3">
                <div className="flex items-start gap-3 min-w-0">
                  <div
                    className={`h-10 w-10 shrink-0 rounded-xl border flex items-center justify-center ${
                      decision
                        ? "bg-cyan-500/15 border-cyan-500/30 text-cyan-300"
                        : "bg-violet-500/15 border-violet-500/30 text-violet-300"
                    }`}
                  >
                    {decision ? <Zap className="h-5 w-5" /> : <Cpu className="h-5 w-5" />}
                  </div>
                  <div className="min-w-0 space-y-1">
                    <div className="text-sm font-semibold text-white flex flex-wrap items-center gap-2">
                      <span>{m.name}</span>
                      {m.isBuiltin && (
                        <span className="text-[10px] rounded bg-emerald-500/15 border border-emerald-500/30 px-1.5 py-0.5 text-emerald-300">
                          Built-in Engine
                        </span>
                      )}
                    </div>
                    <div className="text-xs text-slate-400 font-mono truncate">
                      {m.provider} • {m.modelId}
                    </div>
                    <div className="flex flex-wrap items-center gap-1.5 pt-1">
                      <span
                        className={`rounded-md border px-2 py-0.5 text-[10px] font-semibold ${costBadgeClass(m.costTier)}`}
                      >
                        {formatLabel.costTier(m.costTier || (decision ? "system1_probability" : "balanced"))}
                      </span>
                      <span className="rounded-md bg-slate-950 border border-slate-800 px-2 py-0.5 text-[10px] font-medium text-indigo-300">
                        {formatLabel.reasoningEffort(m.reasoningEffort || (decision ? "none" : "medium"))}
                      </span>
                    </div>
                  </div>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  <button
                    onClick={() => testConnection(m.id)}
                    disabled={testingId === m.id}
                    className="inline-flex items-center gap-1 rounded-lg bg-slate-800 hover:bg-slate-700 px-2.5 py-1.5 text-xs text-indigo-300"
                  >
                    <Play className="h-3 w-3" /> {testingId === m.id ? "Testing..." : "Test"}
                  </button>
                  {!m.isBuiltin && can("eval:model:manage") && (
                    <>
                      <button
                        onClick={() => setEditing(m)}
                        className="text-xs text-slate-400 hover:text-white px-1.5"
                      >
                        Edit
                      </button>
                      <button onClick={() => deleteModel(m.id)} className="text-rose-400 hover:text-rose-300">
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </>
                  )}
                </div>
              </div>

              {decision && (
                <div className="rounded-xl bg-cyan-950/30 border border-cyan-800/40 px-3 py-2 text-[11px] text-cyan-200/90">
                  Evaluates structured <code className="font-mono text-cyan-300">noul</code> (boolean probability),{" "}
                  <code className="font-mono text-cyan-300">choice</code>, and{" "}
                  <code className="font-mono text-cyan-300">score</code> primitives via{" "}
                  <code className="font-mono text-cyan-300">/v1/systemone</code> with zero free-text token overhead.
                </div>
              )}

              {tr && (
                <div
                  className={`rounded-xl border px-3 py-2 text-xs flex items-center gap-2 ${
                    tr.success
                      ? "bg-emerald-950/60 border-emerald-800/60 text-emerald-200"
                      : "bg-rose-950/60 border-rose-800/60 text-rose-200"
                  }`}
                >
                  {tr.success ? (
                    <CheckCircle2 className="h-4 w-4 shrink-0" />
                  ) : (
                    <AlertCircle className="h-4 w-4 shrink-0" />
                  )}
                  <span className="truncate">
                    {tr.success ? `Connected (${tr.durationMs}ms): ${tr.reply}` : `Failed: ${tr.error}`}
                  </span>
                </div>
              )}
            </div>
          );
        })}
      </div>

      {editing && (
        <div className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4">
          <form
            onSubmit={saveModel}
            className="w-full max-w-lg rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4 max-h-[92vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold text-white">
                {editing.id ? "Edit AI Model" : "Register AI Model"}
              </h3>
              <button type="button" onClick={() => setEditing(null)}>
                <X className="h-4 w-4 text-slate-400" />
              </button>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Display Alias *</label>
              <input
                required
                value={editing.name || ""}
                onChange={(e) => setEditing({ ...editing, name: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Provider</label>
                <select
                  value={editing.provider || "openai"}
                  onChange={(e) => {
                    const p = providers.find((x) => x.id === e.target.value);
                    const isDec = p?.category === "decision";
                    setEditing({
                      ...editing,
                      provider: e.target.value,
                      baseUrl: p?.defaultBaseUrl || "",
                      modelId: p?.supportedModels?.[0] || "",
                      reasoningEffort: isDec ? "none" : editing.reasoningEffort || "medium",
                      costTier: isDec ? "system1_probability" : editing.costTier || "balanced",
                    });
                  }}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  {providers
                    .filter((p) => p.id !== "builtin" && p.id !== "builtin-jev")
                    .map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name} ({formatLabel.providerCategory(p.category)})
                      </option>
                    ))}
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Model ID *</label>
                <input
                  required
                  value={editing.modelId || ""}
                  onChange={(e) => setEditing({ ...editing, modelId: e.target.value })}
                  placeholder="jev-latest / gpt-4o-mini / claude-3-7-sonnet-latest"
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Default Thinking / Reasoning Effort</label>
                <select
                  value={editing.reasoningEffort || "medium"}
                  onChange={(e) => setEditing({ ...editing, reasoningEffort: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="none">{formatLabel.reasoningEffort("none")}</option>
                  <option value="low">{formatLabel.reasoningEffort("low")}</option>
                  <option value="medium">{formatLabel.reasoningEffort("medium")}</option>
                  <option value="high">{formatLabel.reasoningEffort("high")}</option>
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Cost &amp; Compute Tier</label>
                <select
                  value={editing.costTier || "balanced"}
                  onChange={(e) => setEditing({ ...editing, costTier: e.target.value })}
                  className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-xs text-white"
                >
                  <option value="system1_probability">{formatLabel.costTier("system1_probability")}</option>
                  <option value="fast_economy">{formatLabel.costTier("fast_economy")}</option>
                  <option value="balanced">{formatLabel.costTier("balanced")}</option>
                  <option value="deep_thinking">{formatLabel.costTier("deep_thinking")}</option>
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Base URL (optional for CLI)</label>
              <input
                value={editing.baseUrl || ""}
                onChange={(e) => setEditing({ ...editing, baseUrl: e.target.value })}
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">
                API Key {editing.provider?.endsWith("-cli") ? "(Optional for CLI tools)" : ""}
              </label>
              <input
                type="password"
                value={editing.apiKey || ""}
                onChange={(e) => setEditing({ ...editing, apiKey: e.target.value })}
                placeholder={
                  editing.hasApiKey
                    ? "Leave blank to keep existing key"
                    : editing.provider?.endsWith("-cli")
                    ? "CLI uses local binary authentication (gemini / grok / copilot)"
                    : "Leave blank to inherit from env (GEMINI_API_KEY, XAI_API_KEY, GITHUB_TOKEN)"
                }
                className="w-full rounded-xl bg-slate-950 border border-slate-800 px-3 py-2 text-sm text-white"
              />
              <p className="text-[10px] text-slate-500 mt-1">
                OpenAI-compatible endpoints (Gemini, Grok, Copilot) automatically authenticate via Bearer token or environment variables.
              </p>
            </div>
            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEditing(null)}
                className="rounded-xl bg-slate-800 px-4 py-2 text-xs text-slate-300"
              >
                Cancel
              </button>
              <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white">
                Save Model
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
