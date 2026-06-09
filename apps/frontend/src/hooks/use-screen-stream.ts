"use client";

import { useEffect, useRef, useCallback } from "react";

export interface ScreenInputEvent {
  type: "touch_start" | "touch_move" | "touch_end" | "key" | "mouse";
  x?: number;
  y?: number;
  identifier?: number;
  key?: string;
  buttons?: number;
}

interface UseScreenStreamOptions {
  emulatorId: string;
  canvasRef: React.RefObject<HTMLCanvasElement | null>;
  enabled: boolean;
}

export function useScreenStream({ emulatorId, canvasRef, enabled }: UseScreenStreamOptions) {
  const wsRef = useRef<WebSocket | null>(null);

  const sendEvent = useCallback((ev: ScreenInputEvent) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(ev));
    }
  }, []);

  useEffect(() => {
    if (!enabled) return;

    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const url = `${proto}//${window.location.host}/ws/emulators/${emulatorId}/screen`;
    const ws = new WebSocket(url);
    wsRef.current = ws;
    ws.binaryType = "arraybuffer";

    ws.onmessage = (e) => {
      const canvas = canvasRef.current;
      if (!canvas || !(e.data instanceof ArrayBuffer)) return;
      const blob = new Blob([e.data], { type: "image/png" });
      const url = URL.createObjectURL(blob);
      const img = new Image();
      img.onload = () => {
        const ctx = canvas.getContext("2d");
        if (!ctx) return;
        // Resize canvas to match the image on first frame
        if (canvas.width !== img.width || canvas.height !== img.height) {
          canvas.width = img.width;
          canvas.height = img.height;
        }
        ctx.drawImage(img, 0, 0);
        URL.revokeObjectURL(url);
      };
      img.src = url;
    };

    return () => {
      ws.close();
      wsRef.current = null;
    };
  }, [emulatorId, canvasRef, enabled]);

  return { sendEvent };
}
