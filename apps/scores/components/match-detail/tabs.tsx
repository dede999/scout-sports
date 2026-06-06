"use client";

import { useState } from "react";

type TabKey = "timeline" | "stats";

const TABS: { key: TabKey; label: string }[] = [
  { key: "timeline", label: "Timeline" },
  { key: "stats",    label: "Estatísticas" },
];

export function MatchDetailTabs({
  timeline,
  stats,
}: {
  timeline: React.ReactNode;
  stats: React.ReactNode;
}) {
  const [active, setActive] = useState<TabKey>("timeline");

  const content: Record<TabKey, React.ReactNode> = { timeline, stats };

  return (
    <>
      <div className="flex gap-1 bg-ink rounded-xl p-1 mb-4">
        {TABS.map(tab => (
          <button
            key={tab.key}
            onClick={() => setActive(tab.key)}
            className={`flex-1 py-2 text-sm font-medium rounded-lg transition-colors ${
              active === tab.key
                ? "bg-slate text-frost"
                : "text-frost/40 hover:text-frost/70"
            }`}
          >
            {tab.label}
          </button>
        ))}
      </div>
      {content[active]}
    </>
  );
}
