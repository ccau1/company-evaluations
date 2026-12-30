import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { Check, ChevronDown, Moon, Palette, Sun } from "lucide-react";

export type ThemeMode = "light" | "sand" | "nordic" | "dark" | "obsidian";

export const THEME_STORAGE_KEY = "procureai_theme";
export const THEME_COOKIE_NAME = "procureai_theme";

export interface ThemeOption {
  id: ThemeMode;
  label: string;
  description: string;
  colorScheme: "light" | "dark";
  preview: {
    canvas: string;
    surface: string;
    accent: string;
  };
}

export const THEME_OPTIONS: ThemeOption[] = [
  {
    id: "light",
    label: "Daylight",
    description: "Crisp porcelain & white workspace",
    colorScheme: "light",
    preview: { canvas: "#f3f6fa", surface: "#ffffff", accent: "#4f46e5" },
  },
  {
    id: "sand",
    label: "Warm Paper",
    description: "Low-glare ivory & stone for reading",
    colorScheme: "light",
    preview: { canvas: "#f5f1e8", surface: "#fffdf9", accent: "#3d5a80" },
  },
  {
    id: "nordic",
    label: "Frost Slate",
    description: "Cool architectural slate & cobalt",
    colorScheme: "light",
    preview: { canvas: "#eaf0f6", surface: "#f8fafc", accent: "#0369a1" },
  },
  {
    id: "dark",
    label: "Midnight",
    description: "Deep navy-slate command center",
    colorScheme: "dark",
    preview: { canvas: "#020617", surface: "#0f172a", accent: "#6366f1" },
  },
  {
    id: "obsidian",
    label: "Graphite",
    description: "Neutral matte carbon & iris",
    colorScheme: "dark",
    preview: { canvas: "#0c0d10", surface: "#16181d", accent: "#6e6ade" },
  },
];

const VALID_THEME_MAP = new Map<string, ThemeOption>(THEME_OPTIONS.map((t) => [t.id, t]));

export function isValidTheme(raw?: string | null): raw is ThemeMode {
  return Boolean(raw && VALID_THEME_MAP.has(raw));
}

export function normalizeTheme(raw?: string | null): ThemeMode {
  return isValidTheme(raw) ? raw : "dark";
}

export function getThemeOption(mode: ThemeMode): ThemeOption {
  return VALID_THEME_MAP.get(mode) || THEME_OPTIONS[3];
}

export function parseThemeCookie(cookieHeader?: string): ThemeMode {
  if (!cookieHeader) return "dark";
  const match = cookieHeader.match(/(?:^|;\s*)procureai_theme=([a-z0-9_-]+)(?:;|$)/i);
  return match ? normalizeTheme(match[1]) : "dark";
}

interface ThemeContextValue {
  theme: ThemeMode;
  currentTheme: ThemeOption;
  setTheme: (next: ThemeMode) => void;
  cycleTheme: () => void;
  themes: ThemeOption[];
}

const ThemeContext = createContext<ThemeContextValue>({
  theme: "dark",
  currentTheme: THEME_OPTIONS[3],
  setTheme: () => {},
  cycleTheme: () => {},
  themes: THEME_OPTIONS,
});

function applyThemeToDOM(mode: ThemeMode) {
  if (typeof document === "undefined") return;
  const opt = getThemeOption(mode);
  const root = document.documentElement;
  root.setAttribute("data-theme", opt.id);
  root.style.colorScheme = opt.colorScheme;
}

function persistThemePreference(mode: ThemeMode) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(THEME_STORAGE_KEY, mode);
  } catch {
    // ignore storage quota/privacy restrictions
  }
  document.cookie = `${THEME_COOKIE_NAME}=${mode}; path=/; max-age=31536000; SameSite=Lax`;
}

export function ThemeProvider({
  initialTheme = "dark",
  children,
}: {
  initialTheme?: ThemeMode;
  children: React.ReactNode;
}) {
  const [theme, setThemeState] = useState<ThemeMode>(() => normalizeTheme(initialTheme));

  useEffect(() => {
    try {
      const saved = window.localStorage.getItem(THEME_STORAGE_KEY);
      if (isValidTheme(saved)) {
        if (saved !== theme) {
          setThemeState(saved);
        }
        applyThemeToDOM(saved);
        document.cookie = `${THEME_COOKIE_NAME}=${saved}; path=/; max-age=31536000; SameSite=Lax`;
        return;
      }
    } catch {
      // ignore
    }
    applyThemeToDOM(theme);
  }, []);

  const setTheme = useCallback((next: ThemeMode) => {
    const resolved = normalizeTheme(next);
    setThemeState(resolved);
    applyThemeToDOM(resolved);
    persistThemePreference(resolved);
  }, []);

  const cycleTheme = useCallback(() => {
    setThemeState((prev) => {
      const idx = THEME_OPTIONS.findIndex((t) => t.id === prev);
      const next = THEME_OPTIONS[(idx + 1) % THEME_OPTIONS.length].id;
      applyThemeToDOM(next);
      persistThemePreference(next);
      return next;
    });
  }, []);

  const currentTheme = useMemo(() => getThemeOption(theme), [theme]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      theme,
      currentTheme,
      setTheme,
      cycleTheme,
      themes: THEME_OPTIONS,
    }),
    [theme, currentTheme, setTheme, cycleTheme]
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  return useContext(ThemeContext);
}

function ThemeSwatch({ preview }: { preview: ThemeOption["preview"] }) {
  return (
    <span
      aria-hidden="true"
      className="relative inline-flex h-4 w-4 rounded-full border border-black/15 dark:border-white/15 overflow-hidden shrink-0 shadow-inner"
      style={{ backgroundColor: preview.canvas }}
    >
      <span
        className="absolute right-0 top-0 bottom-0 w-1/2"
        style={{ backgroundColor: preview.accent }}
      />
      <span
        className="absolute left-0.5 top-0.5 h-1.5 w-1.5 rounded-full"
        style={{ backgroundColor: preview.surface }}
      />
    </span>
  );
}

export function ThemeSwitcher({
  variant = "select",
  className = "",
}: {
  variant?: "select" | "pill";
  className?: string;
}) {
  const { theme, currentTheme, setTheme, themes } = useTheme();
  const [open, setOpen] = useState(false);
  const dropdownRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDocDown = (e: MouseEvent) => {
      if (dropdownRef.current && !dropdownRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDocDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDocDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  // Compact dropdown trigger pill (for headers, mobile top bar, and LoginPage)
  if (variant === "pill") {
    const isLight = currentTheme.colorScheme === "light";
    return (
      <div ref={dropdownRef} className={`relative ${className}`}>
        <button
          type="button"
          onClick={() => setOpen((v) => !v)}
          aria-expanded={open}
          title="Select color theme"
          className="theme-switcher-pill inline-flex items-center gap-2 rounded-xl border px-3 py-1.5 text-xs font-medium transition shrink-0 whitespace-nowrap"
        >
          <ThemeSwatch preview={currentTheme.preview} />
          <span>{currentTheme.label}</span>
          {isLight ? (
            <Sun className="h-3 w-3 opacity-70" />
          ) : (
            <Moon className="h-3 w-3 opacity-70" />
          )}
          <ChevronDown className={`h-3 w-3 opacity-70 transition-transform ${open ? "rotate-180" : ""}`} />
        </button>

        {open && (
          <div className="absolute right-0 mt-2 w-56 z-50 rounded-2xl bg-slate-900 border border-slate-700 shadow-2xl p-2 space-y-1">
            <div className="px-2 py-1 flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-wider text-slate-500">
              <Palette className="h-3 w-3" /> Select Theme
            </div>
            {themes.map((opt) => {
              const active = opt.id === theme;
              return (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => {
                    setTheme(opt.id);
                    setOpen(false);
                  }}
                  className={`w-full flex items-center justify-between gap-2.5 rounded-xl px-2.5 py-2 text-left transition ${
                    active
                      ? "bg-indigo-600/20 text-indigo-200 border border-indigo-500/30"
                      : "hover:bg-slate-800/90 text-slate-200 border border-transparent"
                  }`}
                >
                  <div className="flex items-center gap-2.5 min-w-0">
                    <ThemeSwatch preview={opt.preview} />
                    <div className="min-w-0">
                      <div className="text-xs font-semibold text-white truncate">{opt.label}</div>
                      <div className="text-[10px] text-slate-400 truncate">{opt.description}</div>
                    </div>
                  </div>
                  {active && <Check className="h-3.5 w-3.5 text-indigo-400 shrink-0" />}
                </button>
              );
            })}
          </div>
        )}
      </div>
    );
  }

  // Compact single-row dropdown selector (used inside the bottom sidebar account menu)
  return (
    <div className={`relative flex items-center ${className}`}>
      <span className="pointer-events-none absolute left-2.5 flex items-center">
        <ThemeSwatch preview={currentTheme.preview} />
      </span>
      <select
        aria-label="Color theme"
        value={theme}
        onChange={(e) => setTheme(e.target.value as ThemeMode)}
        className="w-full rounded-lg bg-slate-950 border border-slate-800 pl-8 py-1.5 text-xs font-medium text-white cursor-pointer"
      >
        {themes.map((opt) => (
          <option key={opt.id} value={opt.id}>
            {opt.label} ({opt.colorScheme === "light" ? "Light" : "Dark"})
          </option>
        ))}
      </select>
    </div>
  );
}
