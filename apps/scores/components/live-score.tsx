"use client";

import { useEffect, useRef, useState } from "react";
import { LiveDot } from "@/components/live-dot";

type Score = { home?: number; away?: number };
type Clock = { elapsed?: number; added_time?: number };

interface LiveState {
  status: string;
  score: Score;
  clock: Clock;
}

function formatClock(clock: Clock): string {
  if (!clock?.elapsed) return "";
  return clock.added_time
    ? `${clock.elapsed}'+${clock.added_time}`
    : `${clock.elapsed}'`;
}

// useLiveScore connects to the WebSocket for a match and returns the latest
// score/clock/status, falling back to the server-rendered initial state.
function useLiveScore(matchId: string, initial: LiveState): LiveState {
  const [state, setState] = useState(initial);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const base = (process.env.NEXT_PUBLIC_WS_URL ?? "ws://localhost:8080").replace(/\/$/, "");
    let closed = false;

    function connect() {
      if (closed) return;
      const ws = new WebSocket(`${base}/v1/live/matches/${matchId}`);
      wsRef.current = ws;

      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data as string);
          if (msg.type === "match_update") {
            setState({
              status: msg.status ?? initial.status,
              score:  msg.score  ?? initial.score,
              clock:  msg.clock  ?? initial.clock,
            });
          }
        } catch {}
      };

      ws.onclose = () => {
        // Reconnect after 3s if not deliberately closed.
        if (!closed) setTimeout(connect, 3000);
      };
    }

    connect();
    return () => {
      closed = true;
      wsRef.current?.close();
    };
  }, [matchId]);

  return state;
}

// LiveScoreDisplay renders the score/clock area of a match header and keeps it
// up to date via WebSocket. Only mounted for live/halftime matches.
export function LiveScoreDisplay({
  matchId,
  initialStatus,
  initialScore,
  initialClock,
}: {
  matchId: string;
  initialStatus: string;
  initialScore: Score;
  initialClock: Clock;
}) {
  const { status, score, clock } = useLiveScore(matchId, {
    status: initialStatus,
    score:  initialScore,
    clock:  initialClock,
  });

  const isLive     = status === "live";
  const isHalftime = status === "halftime";
  const isFinished = status === "finished";

  return (
    <div className="flex flex-col items-center gap-1 shrink-0">
      <span className="text-frost text-4xl font-bold tabular-nums tracking-tight">
        {score.home ?? 0}
        <span className="text-frost/20 mx-2.5">—</span>
        {score.away ?? 0}
      </span>

      {isLive && (
        <div className="flex items-center gap-1.5 text-signal text-sm">
          <LiveDot />
          <span className="font-mono text-xs">{formatClock(clock)}</span>
        </div>
      )}
      {isHalftime && (
        <span className="text-gold text-xs font-medium">Intervalo</span>
      )}
      {isFinished && (
        <span className="text-frost/30 text-xs">Encerrado</span>
      )}
    </div>
  );
}
