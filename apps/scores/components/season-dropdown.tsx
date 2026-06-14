"use client";

import { useState, useRef, useEffect } from "react";
import { useRouter } from "next/navigation";
import { formatSeasonLabel } from "@/lib/format";

export { formatSeasonLabel };

export function SeasonDropdown({
  slug, current, seasons, countryCode,
}: {
  slug: string; current: number; seasons: number[]; countryCode?: string;
}) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const router = useRouter();

  useEffect(() => {
    if (!open) return;
    function handler(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    }
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, [open]);

  const label = formatSeasonLabel(current, countryCode);
  const visible = seasons.slice(0, 12);

  return (
    <div ref={ref} className="relative">
      <button
        onClick={() => setOpen(o => !o)}
        className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-sm font-medium transition-colors border ${
          open
            ? "bg-white/8 text-frost border-white/15"
            : "bg-white/5 text-frost/70 hover:text-frost hover:bg-white/8 border-white/8"
        }`}
      >
        <span>{label}</span>
        <svg
          className={`w-3.5 h-3.5 transition-transform ${open ? "rotate-180" : ""}`}
          fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2.5}
        >
          <path strokeLinecap="round" strokeLinejoin="round" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {open && (
        <div className="absolute left-0 top-full mt-2 z-50 bg-ink border border-white/8 rounded-xl shadow-2xl py-1.5 min-w-[140px]">
          {visible.map(s => {
            const lbl = formatSeasonLabel(s, countryCode);
            const isActive = s === current;
            return (
              <button
                key={s}
                onClick={() => {
                  setOpen(false);
                  router.push(`/competitions/${slug}/${s}`);
                }}
                className={`w-full text-left px-3.5 py-2 text-sm transition-colors ${
                  isActive
                    ? "text-signal font-semibold"
                    : "text-frost/60 hover:text-frost hover:bg-white/5"
                }`}
              >
                {lbl}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
