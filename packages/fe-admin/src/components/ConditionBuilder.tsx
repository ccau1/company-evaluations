import React from "react";
import { Filter, Plus, Trash2 } from "lucide-react";
import type { ConditionClause } from "../types";

const CONDITION_FIELDS: { value: string; label: string; numeric?: boolean; placeholder: string }[] = [
  { value: "contractTier", label: "Contract Tier", placeholder: "ENTERPRISE_EXECUTION, GROWTH" },
  { value: "company.country", label: "Vendor Country", placeholder: "US, GB, DE, SG" },
  { value: "company.estimatedRunwayMonths", label: "Cash Runway (months)", numeric: true, placeholder: "18" },
  { value: "company.estimatedDebtToEquity", label: "Debt-to-Equity Ratio", numeric: true, placeholder: "1.5" },
  { value: "company.yearsInMarket", label: "Years in Market", numeric: true, placeholder: "3" },
  { value: "company.certifications", label: "Vendor Certifications", placeholder: "SOC2 Type II, ISO 27001" },
  { value: "sectorId", label: "Sector ID / Slug", placeholder: "fintech-core-banking" },
  { value: "clientId", label: "Client ID", placeholder: "cli_northstar" },
];

const STRING_OPS = [
  { value: "IN", label: "is one of" },
  { value: "NOT_IN", label: "is not in" },
  { value: "CONTAINS", label: "contains" },
];

const NUMERIC_OPS = [
  { value: "LT", label: "< less than" },
  { value: "LTE", label: "<= at most" },
  { value: "GT", label: "> greater than" },
  { value: "GTE", label: ">= at least" },
];

export function formatConditionSummary(clauses?: ConditionClause[]): string {
  if (!clauses || clauses.length === 0) return "Always applies";
  return clauses
    .map((c) => {
      const f = CONDITION_FIELDS.find((x) => x.value === c.field)?.label || c.field;
      return `${f} ${c.operator} [${(c.values || []).join(", ")}]`;
    })
    .join(" AND ");
}

export function ConditionBuilder({
  conditions = [],
  onChange,
  label = "Activation Conditions (Optional)",
  emptyText = "Applies unconditionally when empty.",
}: {
  conditions?: ConditionClause[];
  onChange: (next: ConditionClause[]) => void;
  label?: string;
  emptyText?: string;
}) {
  function addClause() {
    onChange([...conditions, { field: "contractTier", operator: "IN", values: ["ENTERPRISE_EXECUTION"] }]);
  }

  function updateClause(idx: number, patch: Partial<ConditionClause>) {
    const next = [...conditions];
    const merged = { ...next[idx], ...patch };
    const meta = CONDITION_FIELDS.find((f) => f.value === merged.field);
    if (patch.field) {
      merged.operator = meta?.numeric ? "LT" : "IN";
      if (!merged.values || merged.values.length === 0) {
        merged.values = [meta?.placeholder.split(",")[0].trim() || ""];
      }
    }
    next[idx] = merged;
    onChange(next);
  }

  function removeClause(idx: number) {
    onChange(conditions.filter((_, i) => i !== idx));
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-[11px] font-semibold text-slate-400 inline-flex items-center gap-1.5">
          <Filter className="h-3 w-3 text-indigo-400" /> {label}
        </span>
        <button
          type="button"
          onClick={addClause}
          className="shrink-0 whitespace-nowrap inline-flex items-center gap-1 text-[11px] font-medium text-indigo-400 hover:text-indigo-300"
        >
          <Plus className="h-3 w-3" /> Add Condition
        </button>
      </div>

      {conditions.length === 0 ? (
        <div className="text-[11px] text-slate-500 italic">{emptyText}</div>
      ) : (
        <div className="space-y-1.5">
          {conditions.map((c, idx) => {
            const meta = CONDITION_FIELDS.find((f) => f.value === c.field);
            const ops = meta?.numeric ? NUMERIC_OPS : STRING_OPS;
            return (
              <div
                key={idx}
                className="grid grid-cols-1 sm:grid-cols-12 gap-1.5 items-center rounded-lg bg-slate-950/70 border border-slate-800 p-2"
              >
                <select
                  value={c.field}
                  onChange={(e) => updateClause(idx, { field: e.target.value })}
                  className="sm:col-span-4 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                >
                  {CONDITION_FIELDS.map((f) => (
                    <option key={f.value} value={f.value}>
                      {f.label}
                    </option>
                  ))}
                </select>
                <select
                  value={c.operator}
                  onChange={(e) => updateClause(idx, { operator: e.target.value })}
                  className="sm:col-span-3 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                >
                  {ops.map((op) => (
                    <option key={op.value} value={op.value}>
                      {op.label}
                    </option>
                  ))}
                </select>
                <div className="sm:col-span-5 flex items-center gap-1.5">
                  <input
                    value={(c.values || []).join(", ")}
                    onChange={(e) =>
                      updateClause(idx, {
                        values: e.target.value
                          .split(",")
                          .map((v) => v.trim())
                          .filter(Boolean),
                      })
                    }
                    placeholder={meta?.placeholder || "Value(s)"}
                    className="flex-1 min-w-0 rounded-lg bg-slate-900 border border-slate-800 px-2.5 py-1.5 text-xs text-white"
                  />
                  <button
                    type="button"
                    onClick={() => removeClause(idx)}
                    className="p-1 text-rose-400 hover:text-rose-300 shrink-0"
                    title="Remove condition"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
