import React, { useEffect, useMemo, useRef, useState } from "react";
import { ArrowRight, Building2, Check, ChevronDown, Layers, Search, X } from "lucide-react";
import type { Client } from "../types";

interface Props {
  clients: Client[];
  selectedClientId: string;
  onSelectClient: (clientId: string) => void;
  onViewAllClients: () => void;
}

export function ClientScopeSelector({
  clients,
  selectedClientId,
  onSelectClient,
  onViewAllClients,
}: Props) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const rootRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const selectedClient = useMemo(
    () => clients.find((c) => c.id === selectedClientId) || null,
    [clients, selectedClientId]
  );

  const trimmedQuery = query.trim().toLowerCase();

  const filteredClients = useMemo(() => {
    if (!trimmedQuery) return clients;
    return clients.filter(
      (c) =>
        c.name.toLowerCase().includes(trimmedQuery) ||
        (c.industry && c.industry.toLowerCase().includes(trimmedQuery)) ||
        (c.primaryContactName && c.primaryContactName.toLowerCase().includes(trimmedQuery))
    );
  }, [clients, trimmedQuery]);

  const showAllOption = !trimmedQuery || "all clients".includes(trimmedQuery);

  useEffect(() => {
    if (!open) {
      setQuery("");
      return;
    }
    const timer = window.setTimeout(() => inputRef.current?.focus(), 15);
    const onDocDown = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDocDown);
    document.addEventListener("keydown", onKey);
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("mousedown", onDocDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div ref={rootRef} className="relative">
      <div className="px-1 pb-1.5 flex items-center justify-between text-[10px] font-semibold uppercase tracking-wider text-slate-500">
        <span>Client</span>
        {selectedClient && (
          <button
            type="button"
            onClick={() => onSelectClient("")}
            className="text-indigo-400 hover:text-indigo-300 font-medium normal-case tracking-normal"
          >
            All
          </button>
        )}
      </div>

      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        className="w-full flex items-center justify-between gap-2.5 rounded-xl bg-slate-950/80 hover:bg-slate-950 border border-slate-800 px-3 py-2 text-left transition"
      >
        <div className="flex items-center gap-2.5 min-w-0">
          <div
            className={`h-7 w-7 rounded-lg border flex items-center justify-center shrink-0 ${
              selectedClient
                ? "bg-indigo-500/15 border-indigo-500/30 text-indigo-300"
                : "bg-slate-800/90 border-slate-700 text-slate-300"
            }`}
          >
            {selectedClient ? <Building2 className="h-3.5 w-3.5" /> : <Layers className="h-3.5 w-3.5" />}
          </div>
          <div className="min-w-0">
            <div className="text-xs font-semibold text-white truncate">
              {selectedClient ? selectedClient.name : "All Clients"}
            </div>
            <div className="text-[11px] text-slate-400 truncate">
              {selectedClient
                ? selectedClient.industry || "Focused client scope"
                : `${clients.length} visible client${clients.length === 1 ? "" : "s"}`}
            </div>
          </div>
        </div>
        <ChevronDown
          className={`h-3.5 w-3.5 text-slate-400 shrink-0 transition-transform ${open ? "rotate-180" : ""}`}
        />
      </button>

      {open && (
        <div className="absolute left-0 right-0 mt-2 z-40 rounded-xl bg-slate-900 border border-slate-700 shadow-2xl overflow-hidden">
          {/* Search Box */}
          <div className="p-2 border-b border-slate-800">
            <div className="relative flex items-center">
              <Search className="h-3.5 w-3.5 text-slate-400 absolute left-2.5 pointer-events-none" />
              <input
                ref={inputRef}
                type="text"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Filter clients..."
                className="w-full rounded-lg bg-slate-950 border border-slate-800 pl-8 pr-7 py-1.5 text-xs text-white focus:border-indigo-500 focus:outline-none"
              />
              {query && (
                <button
                  type="button"
                  onClick={() => setQuery("")}
                  className="absolute right-2 text-slate-400 hover:text-white"
                  aria-label="Clear filter"
                >
                  <X className="h-3 w-3" />
                </button>
              )}
            </div>
          </div>

          {/* Selectable Options: All Clients + Filtered Clients */}
          <div className="max-h-56 overflow-y-auto p-1.5 space-y-0.5">
            {showAllOption && (
              <button
                type="button"
                onClick={() => {
                  onSelectClient("");
                  setOpen(false);
                }}
                className={`w-full flex items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left transition ${
                  !selectedClient
                    ? "bg-indigo-600/20 text-indigo-200 border border-indigo-500/30"
                    : "hover:bg-slate-800/90 text-slate-200 border border-transparent"
                }`}
              >
                <div className="flex items-center gap-2 min-w-0">
                  <Layers className="h-3.5 w-3.5 text-indigo-400 shrink-0" />
                  <div className="min-w-0">
                    <div className="text-xs font-semibold text-white truncate">All Clients</div>
                    <div className="text-[10px] text-slate-400 truncate">
                      Show all {clients.length} client{clients.length === 1 ? "" : "s"} across tabs
                    </div>
                  </div>
                </div>
                {!selectedClient && <Check className="h-3.5 w-3.5 text-indigo-400 shrink-0" />}
              </button>
            )}

            {filteredClients.length === 0 && !showAllOption ? (
              <div className="px-2.5 py-4 text-center text-xs text-slate-400">
                No clients match &ldquo;{query}&rdquo;
              </div>
            ) : (
              filteredClients.map((cli) => {
                const isSelected = cli.id === selectedClientId;
                return (
                  <button
                    key={cli.id}
                    type="button"
                    onClick={() => {
                      onSelectClient(cli.id);
                      setOpen(false);
                    }}
                    className={`w-full flex items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left transition ${
                      isSelected
                        ? "bg-indigo-600/20 text-indigo-200 border border-indigo-500/30"
                        : "hover:bg-slate-800/90 text-slate-200 border border-transparent"
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="text-xs font-semibold text-white truncate">{cli.name}</div>
                      {cli.industry && (
                        <div className="text-[10px] text-slate-400 truncate">{cli.industry}</div>
                      )}
                    </div>
                    {isSelected && <Check className="h-3.5 w-3.5 text-indigo-400 shrink-0" />}
                  </button>
                );
              })
            )}
          </div>

          {/* Always-present footer button at the very end of selector */}
          <div className="p-1.5 border-t border-slate-800 bg-slate-950/60">
            <button
              type="button"
              onClick={() => {
                onViewAllClients();
                setOpen(false);
              }}
              className="w-full flex items-center justify-between gap-2 rounded-lg bg-slate-800/90 hover:bg-slate-800 border border-slate-700/80 px-2.5 py-2 text-xs font-semibold text-indigo-300 transition"
            >
              <span className="inline-flex items-center gap-2">
                <Building2 className="h-3.5 w-3.5" />
                View all clients
              </span>
              <ArrowRight className="h-3.5 w-3.5 shrink-0" />
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
