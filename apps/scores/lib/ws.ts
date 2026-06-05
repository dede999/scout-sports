"use client";
import { useEffect, useState } from "react";

// Hook para receber updates ao vivo de uma partida via WebSocket.
// Reconecta automaticamente após 3s em caso de desconexão.
export function useLiveMatch<T>(matchId: string) {
  const [data, setData] = useState<T | null>(null);

  useEffect(() => {
    let ws: WebSocket;
    let timer: ReturnType<typeof setTimeout>;

    function connect() {
      ws = new WebSocket(
        `${process.env.NEXT_PUBLIC_WS_URL}/matches/${matchId}`
      );
      ws.onmessage = (e) => setData(JSON.parse(e.data));
      ws.onclose = () => { timer = setTimeout(connect, 3000); };
    }

    connect();
    return () => { clearTimeout(timer); ws?.close(); };
  }, [matchId]);

  return data;
}
