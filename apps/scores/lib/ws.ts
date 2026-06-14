"use client";
import { useEffect, useState } from "react";

const WS = process.env.NEXT_PUBLIC_WS_URL ?? "ws://localhost:8080";

// Hook para receber updates ao vivo de uma partida via WebSocket.
// Reconecta automaticamente somente se a conexão já havia sido estabelecida
// (evita loop de reconexão quando o endpoint ainda não existe / retorna 404).
export function useLiveMatch<T>(matchId: string) {
  const [data, setData] = useState<T | null>(null);

  useEffect(() => {
    let ws: WebSocket;
    let timer: ReturnType<typeof setTimeout>;
    let wasOpen = false;

    function connect() {
      ws = new WebSocket(`${WS}/v1/matches/${matchId}`);
      ws.onopen    = () => { wasOpen = true; };
      ws.onmessage = (e) => setData(JSON.parse(e.data) as T);
      ws.onclose   = () => {
        if (wasOpen) {
          wasOpen = false;
          timer = setTimeout(connect, 3000);
        }
      };
    }

    connect();
    return () => { clearTimeout(timer); ws?.close(); };
  }, [matchId]);

  return data;
}
