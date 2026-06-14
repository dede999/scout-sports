function Pulse({ className, style }: { className: string; style?: React.CSSProperties }) {
  return <div className={`rounded bg-white/8 animate-pulse ${className}`} style={style} />;
}

function StatPillSkeleton() {
  return (
    <div className="flex flex-col items-center px-4 py-3 min-w-[72px] gap-1.5">
      <Pulse className="h-7 w-10" />
      <Pulse className="h-2.5 w-14" />
    </div>
  );
}

function SeasonRowSkeleton({ i }: { i: number }) {
  return (
    <tr className="border-b border-white/5">
      <td className="pl-4 pr-2 py-3 w-16">
        <Pulse className="h-3.5 w-10" />
      </td>
      <td className="px-2 py-3">
        <Pulse className="h-3.5" style={{ width: `${80 + (i * 31) % 80}px` }} />
      </td>
      <td className="px-2 py-3 hidden sm:table-cell">
        <Pulse className="h-3.5 w-16" />
      </td>
      <td className="px-2 py-3 hidden md:table-cell">
        <Pulse className="h-3.5 w-20" />
      </td>
      <td className="px-3 py-3 hidden lg:table-cell">
        <div className="flex gap-4">
          {[...Array(4)].map((_, j) => (
            <Pulse key={j} className="h-3.5 w-6" />
          ))}
        </div>
      </td>
    </tr>
  );
}

export default function TeamLoading() {
  return (
    <main className="max-w-5xl mx-auto px-4 py-6">
      {/* Ambient gradient placeholder */}
      <div
        className="absolute inset-x-0 top-0 h-64 pointer-events-none"
        style={{ background: "radial-gradient(ellipse 70% 180px at 40% -20px, #1C273040, transparent 70%)" }}
      />

      {/* Breadcrumb */}
      <div className="flex items-center gap-2 mb-5 relative">
        <Pulse className="h-3.5 w-12" />
        <Pulse className="h-3 w-2" />
        <Pulse className="h-3.5 w-28" />
      </div>

      {/* Hero */}
      <div className="bg-ink rounded-2xl overflow-hidden mb-6 relative">
        {/* Identity row */}
        <div className="flex items-center gap-5 px-6 pt-6 pb-4">
          <Pulse className="w-14 h-14 rounded-xl shrink-0" />
          <div className="space-y-2 flex-1">
            <Pulse className="h-7 w-48" />
            <div className="flex gap-3">
              <Pulse className="h-3.5 w-16" />
              <Pulse className="h-3.5 w-12" />
            </div>
          </div>
        </div>

        {/* Stat pills row */}
        <div className="border-t border-white/8 px-2 py-1">
          <div className="flex items-stretch divide-x divide-white/8">
            {[...Array(4)].map((_, i) => <StatPillSkeleton key={i} />)}
            {/* Sparkline placeholder */}
            <div className="flex flex-col items-center justify-center px-4 py-3 gap-2">
              <Pulse className="h-7 w-24 rounded" />
              <Pulse className="h-2.5 w-20" />
            </div>
          </div>
        </div>
      </div>

      {/* Bento grid */}
      <div className="grid grid-cols-1 lg:grid-cols-[1fr_220px] gap-6 items-start">
        {/* Season history table */}
        <div className="bg-ink rounded-xl overflow-hidden">
          <table className="w-full border-collapse">
            <thead>
              <tr className="border-b border-white/10">
                {["Ano", "Competição", "Colocação", "Resultado", "Stats"].map((h, i) => (
                  <th
                    key={h}
                    className={`px-2 py-2.5 text-left text-xs text-frost/30 font-medium ${
                      i === 2 ? "hidden sm:table-cell" :
                      i === 3 ? "hidden md:table-cell" :
                      i === 4 ? "hidden lg:table-cell" : ""
                    }`}
                  >
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {Array.from({ length: 18 }).map((_, i) => (
                <SeasonRowSkeleton key={i} i={i} />
              ))}
            </tbody>
          </table>
        </div>

        {/* Sidebar */}
        <div className="flex flex-col gap-4">
          {/* W/D/L bar */}
          <div className="bg-ink rounded-xl px-4 py-4 space-y-3">
            <Pulse className="h-3 w-20 mb-1" />
            <div className="flex items-end gap-1 h-20 justify-around px-2">
              <Pulse className="w-8 h-16 rounded-sm" />
              <Pulse className="w-8 h-8 rounded-sm" />
              <Pulse className="w-8 h-10 rounded-sm" />
            </div>
            <div className="flex justify-around">
              {[...Array(3)].map((_, i) => (
                <div key={i} className="flex flex-col items-center gap-1">
                  <Pulse className="h-4 w-8" />
                  <Pulse className="h-3 w-4" />
                </div>
              ))}
            </div>
          </div>

          {/* Points bar chart */}
          <div className="bg-ink rounded-xl px-4 py-4">
            <Pulse className="h-3 w-28 mb-3" />
            <div className="space-y-2">
              {[...Array(8)].map((_, i) => (
                <div key={i} className="flex items-center gap-2">
                  <Pulse className="h-3 w-8 shrink-0" />
                  <Pulse
                    className="h-4 rounded-sm"
                    style={{ width: `${30 + (i * 19 + 20) % 70}%` }}
                  />
                  <Pulse className="h-3 w-6 shrink-0" />
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </main>
  );
}
