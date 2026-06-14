"use client";

import Link from "next/link";
import { useState, useRef, useEffect } from "react";
import type { CompetitionMeta } from "@scout/shared/types";

// ─── Helpers ──────────────────────────────────────────────────────────────────

const COUNTRY_LABEL: Record<string, string> = {
  BRA: "Brasil", ARG: "Argentina", USA: "EUA", GBR: "Inglaterra",
  ESP: "Espanha", DEU: "Alemanha", ITA: "Itália", FRA: "França",
};

function groupByCategory(comps: CompetitionMeta[]): { label: string; items: CompetitionMeta[] }[] {
  const map = new Map<string, CompetitionMeta[]>();
  for (const c of comps) {
    const key = c.country_code ? (COUNTRY_LABEL[c.country_code] ?? c.country_code) : "Internacional";
    const arr = map.get(key) ?? [];
    arr.push(c);
    map.set(key, arr);
  }
  const order = ["Brasil", "Internacional"];
  return [...map.entries()]
    .sort(([a], [b]) => {
      const ai = order.indexOf(a), bi = order.indexOf(b);
      if (ai !== -1 && bi !== -1) return ai - bi;
      if (ai !== -1) return -1;
      if (bi !== -1) return 1;
      return a.localeCompare(b);
    })
    .map(([label, items]) => ({ label, items }));
}

function competitionHref(c: CompetitionMeta): string {
  return `/competitions/${c.slug}/${c.latest_season ?? new Date().getFullYear()}`;
}

// ─── Dropdown ─────────────────────────────────────────────────────────────────

function NavDropdown({ label, items }: { label: string; items: CompetitionMeta[] }) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    function handler(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    }
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, [open]);

  return (
    <div ref={ref} className="relative">
      <button
        onClick={() => setOpen(o => !o)}
        className={`flex items-center gap-1 px-3 py-1.5 rounded-lg text-sm transition-colors ${
          open ? "text-frost bg-white/8" : "text-frost/60 hover:text-frost hover:bg-white/5"
        }`}
      >
        {label}
        <svg
          className={`w-3 h-3 transition-transform ${open ? "rotate-180 text-frost/60" : "text-frost/30"}`}
          fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}
        >
          <path strokeLinecap="round" strokeLinejoin="round" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {open && (
        <div className="absolute left-0 top-full mt-1.5 z-50 bg-ink border border-white/8 rounded-xl shadow-2xl py-1.5 min-w-[200px]">
          {items.map(c => (
            <Link
              key={c.slug}
              href={competitionHref(c)}
              onClick={() => setOpen(false)}
              className="flex items-center gap-2.5 px-3.5 py-2.5 text-sm text-frost/70 hover:text-frost hover:bg-white/5 transition-colors"
            >
              <span className="w-1.5 h-1.5 rounded-full bg-signal/60 shrink-0" />
              {c.name}
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

// ─── Navbar ───────────────────────────────────────────────────────────────────

export function Navbar({ competitions }: { competitions: CompetitionMeta[] }) {
  const groups = groupByCategory(competitions);

  return (
    <header className="sticky top-0 z-40 bg-carbon/95 backdrop-blur-sm border-b border-white/5">
      <div className="max-w-6xl mx-auto px-4 h-12 flex items-center gap-2">
        <Link href="/" className="flex items-center gap-2 mr-3 shrink-0 group">
          <span className="w-6 h-6 rounded-md bg-signal flex items-center justify-center group-hover:bg-live transition-colors">
            <svg className="w-3 h-3 text-carbon" fill="currentColor" viewBox="0 0 24 24">
              <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 14H9V8h2v8zm4 0h-2V8h2v8z"/>
            </svg>
          </span>
          <span className="text-frost font-bold text-sm tracking-tight">Scout</span>
        </Link>

        <nav className="flex items-center gap-0.5 flex-1 min-w-0 overflow-x-auto">
          {groups.map(g => (
            <NavDropdown key={g.label} label={g.label} items={g.items} />
          ))}
        </nav>
      </div>
    </header>
  );
}
