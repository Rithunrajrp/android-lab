"use client";

import { useEffect, useRef, useState, useCallback } from "react";
import type { LogLine } from "@/types";

export interface LogcatFilter {
  level?: string;
  tag?: string;
}

const MAX_LINES = 1000;

function buildWsUrl(emulatorId: string, filter: LogcatFilter): string {
  const host =
    process.env.NEXT_PUBLIC_BACKEND_HOST ||
    (typeof window !== "undefined" ? window.location.hostname : "localhost");
  const url = new URL(`ws://${host}:8080/api/v1/emulators/${emulatorId}/logcat`);
  if (filter.level) url.searchParams.set("level", filter.level);
  if (filter.tag) url.searchParams.set("tag", filter.tag);
  return url.toString();
}

export function useLogcat(emulatorId: string, filter: LogcatFilter = {}) {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [connected, setConnected] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const filterRef = useRef(filter);
  filterRef.current = filter;

  const connect = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
    }
    setError(null);

    const ws = new WebSocket(buildWsUrl(emulatorId, filterRef.current));
    wsRef.current = ws;

    ws.onopen = () => setConnected(true);

    ws.onmessage = (evt) => {
      try {
        const data = JSON.parse(evt.data as string);
        if (data.error) {
          setError(data.error as string);
          ws.close();
          return;
        }
        const line = data as LogLine;
        setLines((prev) => {
          const next = [...prev, line];
          return next.length > MAX_LINES ? next.slice(next.length - MAX_LINES) : next;
        });
      } catch {
        // ignore malformed frames
      }
    };

    ws.onclose = () => setConnected(false);
    ws.onerror = () => setError("WebSocket connection failed");
  }, [emulatorId]);

  const disconnect = useCallback(() => {
    wsRef.current?.close();
    wsRef.current = null;
    setConnected(false);
  }, []);

  const clear = useCallback(() => setLines([]), []);

  // Auto-connect on mount
  useEffect(() => {
    connect();
    return () => {
      wsRef.current?.close();
      wsRef.current = null;
    };
  }, [connect]);

  return { lines, connected, error, connect, disconnect, clear };
}
