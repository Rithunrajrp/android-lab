"use client";

import { useRef, useCallback, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import {
  ChevronLeft,
  Home,
  RotateCcw,
  Volume2,
  VolumeX,
  Power,
  AppWindow,
  Wifi,
  WifiOff,
  Loader2,
  AlertCircle,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { useEmulator } from "@/hooks/use-emulators";
import { useScreenStream } from "@/hooks/use-screen-stream";
import { cn } from "@/lib/utils";

const KEY = {
  home: "Home",
  back: "GoBack",
  recent: "AppSwitch",
  volumeUp: "AudioVolumeUp",
  volumeDown: "AudioVolumeDown",
  power: "Power",
} as const;

// Fixed chrome added around the screen canvas (notch bar + home bar, in px)
const CHROME_H = 64; // 32 top + 32 bottom

export default function EmulatorViewPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const overlayRef = useRef<HTMLDivElement>(null);

  const { data: emulator } = useEmulator(id);
  const isRunning = emulator?.status === "running";

  const { sendEvent, status, error, frameCount, screenSize } = useScreenStream({
    emulatorId: id,
    canvasRef,
    enabled: isRunning,
  });

  // aspect-ratio of the phone shell = screen width / (screen height + top+bottom chrome)
  // Before the first frame we fall back to a sensible default so the placeholder renders.
  const phoneAspectRatio = screenSize
    ? screenSize.width / (screenSize.height + CHROME_H)
    : 9 / 20;

  // ─── Input ─────────────────────────────────────────────────────────────────
  const toEmulatorCoords = useCallback(
    (clientX: number, clientY: number) => {
      const canvas = canvasRef.current;
      const overlay = overlayRef.current;
      if (!canvas || !overlay) return { x: 0, y: 0 };
      const rect = overlay.getBoundingClientRect();
      return {
        x: Math.round((clientX - rect.left) * (canvas.width / rect.width)),
        y: Math.round((clientY - rect.top) * (canvas.height / rect.height)),
      };
    },
    []
  );

  const handlePointerDown = useCallback(
    (e: React.PointerEvent<HTMLDivElement>) => {
      e.currentTarget.setPointerCapture(e.pointerId);
      const { x, y } = toEmulatorCoords(e.clientX, e.clientY);
      sendEvent({ type: "touch_start", x, y, identifier: e.pointerId });
    },
    [sendEvent, toEmulatorCoords]
  );

  const handlePointerMove = useCallback(
    (e: React.PointerEvent<HTMLDivElement>) => {
      if (e.buttons === 0) return;
      const { x, y } = toEmulatorCoords(e.clientX, e.clientY);
      sendEvent({ type: "touch_move", x, y, identifier: e.pointerId });
    },
    [sendEvent, toEmulatorCoords]
  );

  const handlePointerUp = useCallback(
    (e: React.PointerEvent<HTMLDivElement>) => {
      const { x, y } = toEmulatorCoords(e.clientX, e.clientY);
      sendEvent({ type: "touch_end", x, y, identifier: e.pointerId });
    },
    [sendEvent, toEmulatorCoords]
  );

  const sendKey = useCallback(
    (key: string) => sendEvent({ type: "key", key }),
    [sendEvent]
  );

  const [canvasFocused, setCanvasFocused] = useState(false);
  useEffect(() => {
    if (!canvasFocused) return;
    const handler = (e: KeyboardEvent) => {
      e.preventDefault();
      sendEvent({ type: "key", key: e.key });
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [canvasFocused, sendEvent]);

  if (!emulator) return null;

  const showOverlay = status !== "streaming";

  return (
    <div className="flex h-screen flex-col bg-black">
      {/* Top bar */}
      <div className="flex h-12 shrink-0 items-center gap-3 border-b border-white/10 bg-zinc-900 px-4">
        <Button
          variant="ghost"
          size="icon"
          className="h-8 w-8 text-zinc-400 hover:text-white"
          onClick={() => router.back()}
        >
          <ChevronLeft className="h-4 w-4" />
        </Button>
        <span className="text-sm font-medium text-white">{emulator.name}</span>
        <div className="ml-auto flex items-center gap-2">
          {screenSize && (
            <span className="text-xs text-zinc-500 font-mono">
              {screenSize.width}×{screenSize.height}
            </span>
          )}
          {status === "streaming" && (
            <span className="flex items-center gap-1.5 text-xs text-emerald-400">
              <Wifi className="h-3.5 w-3.5" />
              Live · {frameCount}f
            </span>
          )}
          {status === "connecting" && (
            <span className="flex items-center gap-1.5 text-xs text-yellow-400">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              Connecting…
            </span>
          )}
          {(status === "error" || status === "closed") && (
            <span className="flex items-center gap-1.5 text-xs text-red-400">
              <WifiOff className="h-3.5 w-3.5" />
              Disconnected
            </span>
          )}
          <span
            className={cn(
              "rounded-full px-2 py-0.5 text-xs font-medium",
              isRunning ? "bg-emerald-500/20 text-emerald-400" : "bg-red-500/20 text-red-400"
            )}
          >
            {emulator.status}
          </span>
        </div>
      </div>

      {/* Main: phone + side controls */}
      <div className="flex flex-1 items-center justify-center gap-6 overflow-hidden p-6">
        {/*
          Phone shell sizing strategy:
          - height is constrained to 100% of this flex row (fills viewport below top-bar)
          - aspect-ratio is derived from the actual screen pixel dimensions once the
            first frame arrives (falls back to ~9:20 before that)
          - width is therefore computed by the browser from height × aspect-ratio
          - no JavaScript resize listeners, no transform scaling
        */}
        <div
          className="relative flex flex-col overflow-hidden rounded-[2.5rem] border-[10px] border-zinc-700 bg-zinc-900 shadow-2xl"
          style={{
            height: "100%",
            maxHeight: 860,
            aspectRatio: `${phoneAspectRatio}`,
          }}
        >
          {/* Top notch bar */}
          <div className="flex h-8 shrink-0 items-center justify-center bg-zinc-900">
            <div className="h-2.5 w-20 rounded-full bg-zinc-700" />
          </div>

          {/* Screen — fills all remaining height between chrome bars */}
          <div
            className="relative min-h-0 flex-1 overflow-hidden bg-black"
            style={{ cursor: status === "streaming" ? "crosshair" : "default" }}
            onClick={() => setCanvasFocused(true)}
            onBlur={() => setCanvasFocused(false)}
            tabIndex={0}
          >
            {/* Canvas always mounted so ref stays valid */}
            <canvas
              ref={canvasRef}
              className="block h-full w-full"
              style={{ imageRendering: "pixelated" }}
            />

            {/* Touch overlay — sits on top of canvas when streaming */}
            {status === "streaming" && (
              <div
                ref={overlayRef}
                className="absolute inset-0"
                onPointerDown={handlePointerDown}
                onPointerMove={handlePointerMove}
                onPointerUp={handlePointerUp}
                onPointerCancel={handlePointerUp}
              />
            )}

            {/* Status overlay */}
            {showOverlay && (
              <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-black/80 px-6 text-center">
                {!isRunning && (
                  <>
                    <AlertCircle className="h-8 w-8 text-zinc-500" />
                    <p className="text-sm text-zinc-400">
                      Start the emulator to view its screen
                    </p>
                  </>
                )}
                {isRunning && status === "connecting" && (
                  <>
                    <Loader2 className="h-8 w-8 animate-spin text-zinc-400" />
                    <p className="text-sm text-zinc-400">Connecting to gRPC stream…</p>
                    {emulator.grpc_port === 0 && (
                      <p className="mt-1 text-xs text-amber-400">
                        No gRPC port — stop and restart the emulator
                      </p>
                    )}
                  </>
                )}
                {isRunning && (status === "error" || status === "closed") && (
                  <>
                    <AlertCircle className="h-8 w-8 text-red-500" />
                    <p className="text-sm text-red-400">Stream error</p>
                    {error && (
                      <p className="mt-1 text-xs text-zinc-500 break-all">{error}</p>
                    )}
                    {emulator.grpc_port === 0 && (
                      <p className="mt-1 text-xs text-amber-400">
                        gRPC port not set — stop and restart this emulator
                      </p>
                    )}
                  </>
                )}
              </div>
            )}
          </div>

          {/* Bottom home indicator */}
          <div className="flex h-8 shrink-0 items-center justify-center bg-zinc-900">
            <div className="h-1 w-24 rounded-full bg-zinc-600" />
          </div>
        </div>

        {/* Side device controls */}
        <div className="flex flex-col items-center gap-3">
          <DeviceButton
            icon={<Home className="h-4 w-4" />}
            label="Home"
            onClick={() => sendKey(KEY.home)}
          />
          <DeviceButton
            icon={<ChevronLeft className="h-4 w-4" />}
            label="Back"
            onClick={() => sendKey(KEY.back)}
          />
          <DeviceButton
            icon={<AppWindow className="h-4 w-4" />}
            label="Recents"
            onClick={() => sendKey(KEY.recent)}
          />
          <div className="my-1 h-px w-8 bg-zinc-700" />
          <DeviceButton
            icon={<Volume2 className="h-4 w-4" />}
            label="Vol +"
            onClick={() => sendKey(KEY.volumeUp)}
          />
          <DeviceButton
            icon={<VolumeX className="h-4 w-4" />}
            label="Vol –"
            onClick={() => sendKey(KEY.volumeDown)}
          />
          <div className="my-1 h-px w-8 bg-zinc-700" />
          <DeviceButton
            icon={<RotateCcw className="h-4 w-4" />}
            label="Rotate"
            onClick={() => sendKey("RotateCCW")}
          />
          <DeviceButton
            icon={<Power className="h-4 w-4" />}
            label="Power"
            onClick={() => sendKey(KEY.power)}
          />
        </div>
      </div>
    </div>
  );
}

function DeviceButton({
  icon,
  label,
  onClick,
}: {
  icon: React.ReactNode;
  label: string;
  onClick: () => void;
}) {
  return (
    <button
      onClick={onClick}
      title={label}
      className="flex flex-col items-center gap-1 rounded-xl border border-zinc-700 bg-zinc-800 p-3 text-zinc-300 transition hover:border-zinc-500 hover:bg-zinc-700 hover:text-white active:scale-95"
    >
      {icon}
      <span className="text-[10px] leading-none">{label}</span>
    </button>
  );
}
