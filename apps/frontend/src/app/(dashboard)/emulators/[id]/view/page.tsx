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
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { useEmulator } from "@/hooks/use-emulators";
import { useScreenStream } from "@/hooks/use-screen-stream";
import { cn } from "@/lib/utils";

// Android key names per W3C / emulator convention
const KEY = {
  home: "Home",
  back: "GoBack",
  recent: "AppSwitch",
  volumeUp: "AudioVolumeUp",
  volumeDown: "AudioVolumeDown",
  power: "Power",
} as const;

export default function EmulatorViewPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const overlayRef = useRef<HTMLDivElement>(null);

  const { data: emulator } = useEmulator(id);
  const isRunning = emulator?.status === "running";

  const { sendEvent } = useScreenStream({
    emulatorId: id,
    canvasRef,
    enabled: isRunning,
  });

  // Map pointer events on the overlay to emulator coordinates.
  const toEmulatorCoords = useCallback(
    (clientX: number, clientY: number) => {
      const canvas = canvasRef.current;
      const overlay = overlayRef.current;
      if (!canvas || !overlay) return { x: 0, y: 0 };
      const rect = overlay.getBoundingClientRect();
      const scaleX = canvas.width / rect.width;
      const scaleY = canvas.height / rect.height;
      return {
        x: Math.round((clientX - rect.left) * scaleX),
        y: Math.round((clientY - rect.top) * scaleY),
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

  // Forward keyboard events to the emulator when the canvas is focused.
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
        <span
          className={cn(
            "ml-auto rounded-full px-2 py-0.5 text-xs font-medium",
            isRunning
              ? "bg-emerald-500/20 text-emerald-400"
              : "bg-red-500/20 text-red-400"
          )}
        >
          {emulator.status}
        </span>
      </div>

      {/* Main: phone shell + screen */}
      <div className="flex flex-1 items-center justify-center overflow-hidden p-6">
        <div className="flex h-full max-h-[860px] gap-8">
          {/* Phone shell */}
          <div className="relative flex flex-col items-center">
            {/* Bezel */}
            <div
              className="relative flex flex-col overflow-hidden rounded-[2.5rem] border-[6px] border-zinc-700 bg-zinc-900 shadow-2xl"
              style={{ height: "100%" }}
            >
              {/* Top notch bar */}
              <div className="flex h-8 shrink-0 items-center justify-center bg-zinc-900">
                <div className="h-2.5 w-20 rounded-full bg-zinc-700" />
              </div>

              {/* Screen canvas area */}
              <div
                className="relative flex-1 cursor-crosshair overflow-hidden bg-black"
                style={{ aspectRatio: "9/19.5" }}
                onClick={() => setCanvasFocused(true)}
                onBlur={() => setCanvasFocused(false)}
                tabIndex={0}
              >
                {isRunning ? (
                  <>
                    <canvas
                      ref={canvasRef}
                      className="h-full w-full object-contain"
                      style={{ imageRendering: "pixelated" }}
                    />
                    {/* Transparent pointer-event overlay, positioned over canvas */}
                    <div
                      ref={overlayRef}
                      className="absolute inset-0"
                      onPointerDown={handlePointerDown}
                      onPointerMove={handlePointerMove}
                      onPointerUp={handlePointerUp}
                      onPointerCancel={handlePointerUp}
                    />
                  </>
                ) : (
                  <div className="flex h-full items-center justify-center text-zinc-500 text-sm">
                    Start the emulator to view its screen
                  </div>
                )}
              </div>

              {/* Bottom home indicator */}
              <div className="flex h-8 shrink-0 items-center justify-center bg-zinc-900">
                <div className="h-1 w-24 rounded-full bg-zinc-600" />
              </div>
            </div>
          </div>

          {/* Side controls */}
          <div className="flex flex-col items-center justify-center gap-3">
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
            <div className="my-2 h-px w-8 bg-zinc-700" />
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
            <div className="my-2 h-px w-8 bg-zinc-700" />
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
      className="flex flex-col items-center gap-1 rounded-xl border border-zinc-700 bg-zinc-800 p-3 text-zinc-300 transition hover:border-zinc-500 hover:bg-zinc-700 hover:text-white active:scale-95"
      title={label}
    >
      {icon}
      <span className="text-[10px] leading-none">{label}</span>
    </button>
  );
}
