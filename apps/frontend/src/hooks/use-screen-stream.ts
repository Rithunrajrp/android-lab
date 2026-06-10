"use client";

import { useEffect, useRef, useCallback, useState } from "react";

export interface ScreenInputEvent {
  type: "touch_start" | "touch_move" | "touch_end" | "key" | "mouse";
  x?: number;
  y?: number;
  identifier?: number;
  key?: string;
  buttons?: number;
}

export type StreamStatus = "idle" | "connecting" | "streaming" | "error" | "closed";

interface UseScreenStreamOptions {
  emulatorId: string;
  canvasRef: React.RefObject<HTMLCanvasElement | null>;
  enabled: boolean;
}

export function useScreenStream({ emulatorId, canvasRef, enabled }: UseScreenStreamOptions) {
  const wsRef = useRef<WebSocket | null>(null);
  const [status, setStatus] = useState<StreamStatus>("idle");
  const [error, setError] = useState<string | null>(null);
  const [frameCount, setFrameCount] = useState(0);
  const [screenSize, setScreenSize] = useState<{ width: number; height: number } | null>(null);

  const sendEvent = useCallback((ev: ScreenInputEvent) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(ev));
    }
  }, []);

  useEffect(() => {
    if (!enabled) {
      setStatus("idle");
      return;
    }

    setStatus("connecting");
    setError(null);
    setFrameCount(0);
    setScreenSize(null);

    // Connect directly to the Go backend — Next.js dev proxy does not forward WS upgrades.
    const backendHost =
      process.env.NEXT_PUBLIC_BACKEND_HOST || `${window.location.hostname}:8080`;
    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${proto}//${backendHost}/ws/emulators/${emulatorId}/screen`;

    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;
    ws.binaryType = "arraybuffer";

    ws.onopen = () => setStatus("connecting"); // connected but no frame yet

    ws.onmessage = (e) => {
      const canvas = canvasRef.current;
      if (!canvas || !(e.data instanceof ArrayBuffer)) return;

      setStatus("streaming");
      setFrameCount((n) => n + 1);

      const blob = new Blob([e.data], { type: "image/png" });
      const objectUrl = URL.createObjectURL(blob);
      const img = new Image();
      img.onload = () => {
        const ctx = canvas.getContext("2d");
        if (!ctx) return;
        if (canvas.width !== img.width || canvas.height !== img.height) {
          canvas.width = img.width;
          canvas.height = img.height;
          setScreenSize({ width: img.width, height: img.height });
        }
        ctx.drawImage(img, 0, 0);
        URL.revokeObjectURL(objectUrl);
      };
      img.onerror = () => URL.revokeObjectURL(objectUrl);
      img.src = objectUrl;
    };

    ws.onerror = () => {
      setStatus("error");
      setError(`Could not connect to ${wsUrl}`);
    };

    ws.onclose = (e) => {
      if (e.code === 1000 || e.code === 1001) {
        setStatus("closed");
      } else {
        setStatus("error");
        setError(
          e.reason
            ? e.reason
            : `Stream closed (code ${e.code}) — is the emulator running with gRPC enabled?`
        );
      }
    };

    return () => {
      ws.close(1000, "page unmounted");
      wsRef.current = null;
    };
  }, [emulatorId, canvasRef, enabled]);

  return { sendEvent, status, error, frameCount, screenSize };
}
