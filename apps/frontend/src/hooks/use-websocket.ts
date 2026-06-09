"use client";

import { useEffect } from "react";
import { wsClient } from "@/lib/websocket";
import type { WsEventType } from "@/types";

export function useWebSocket() {
  useEffect(() => {
    wsClient.connect();
    return () => {
      // Keep connection alive across pages — only disconnect on app teardown
    };
  }, []);

  return wsClient;
}

export function useWsEvent<T = unknown>(
  event: WsEventType,
  handler: (payload: T) => void,
  deps: unknown[] = []
) {
  useEffect(() => {
    wsClient.connect();
    const off = wsClient.on<T>(event, handler);
    return off;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [event, ...deps]);
}
