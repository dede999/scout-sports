import { StandingsTableSkeleton } from "@/components/standings-table";

function Pulse({ className, style }: { className: string; style?: React.CSSProperties }) {
  return <div className={`rounded bg-white/8 animate-pulse ${className}`} style={style} />;
}

function SideSectionSkeleton({ rows = 8 }: { rows?: number }) {
  return (
    <div className="bg-ink rounded-xl px-4 py-3">
      <Pulse className="h-3 w-24 mb-3" />
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex items-center gap-3 py-2.5 border-b border-white/5 last:border-0">
          <Pulse className="h-3 w-4 shrink-0" />
          <Pulse className="w-2.5 h-2.5 rounded-full shrink-0" />
          <div className="flex-1 min-w-0 space-y-1">
            <Pulse className="h-3.5" style={{ width: `${55 + (i * 23) % 65}px` } as React.CSSProperties} />
            <Pulse className="h-3 w-16" />
          </div>
          <Pulse className="h-3.5 w-6 shrink-0" />
        </div>
      ))}
    </div>
  );
}

export default function CompetitionLoading() {
  return (
    <main className="max-w-6xl mx-auto px-4 py-6">
      {/* Header */}
      <div className="mb-5">
        <div className="flex items-center gap-2 mb-3">
          <Pulse className="h-3.5 w-12" />
          <Pulse className="h-3 w-2" />
          <Pulse className="h-3.5 w-28" />
        </div>
        <div className="flex flex-col sm:flex-row sm:items-end gap-4">
          <div className="space-y-2">
            <Pulse className="h-7 w-52" />
            <Pulse className="h-3.5 w-28" />
          </div>
          <div className="sm:ml-auto flex gap-1.5">
            {[...Array(5)].map((_, i) => (
              <Pulse key={i} className="h-7 w-12 rounded-lg" />
            ))}
          </div>
        </div>
      </div>

      {/* Body */}
      <div className="grid grid-cols-1 lg:grid-cols-[1fr_300px] gap-6 items-start">
        <div>
          <Pulse className="h-3 w-24 mb-3" />
          <StandingsTableSkeleton rows={20} />
        </div>
        <div className="flex flex-col gap-4">
          <SideSectionSkeleton rows={10} />
          <SideSectionSkeleton rows={7} />
        </div>
      </div>
    </main>
  );
}
