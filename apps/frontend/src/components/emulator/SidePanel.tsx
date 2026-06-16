"use client";

import { useState } from "react";
import { ScrollText, ImageUp, Camera, SlidersHorizontal } from "lucide-react";
import { cn } from "@/lib/utils";
import { LogsPanel } from "./LogsPanel";
import { MediaPanel } from "./MediaPanel";
import { CameraPanel } from "./CameraPanel";
import { ControlsPanel } from "./ControlsPanel";

type Tab = "logs" | "media" | "camera" | "controls";

const TABS: { id: Tab; label: string; icon: React.ReactNode }[] = [
  { id: "logs", label: "Logs", icon: <ScrollText className="h-4 w-4" /> },
  { id: "media", label: "Media", icon: <ImageUp className="h-4 w-4" /> },
  { id: "camera", label: "Camera", icon: <Camera className="h-4 w-4" /> },
  { id: "controls", label: "Controls", icon: <SlidersHorizontal className="h-4 w-4" /> },
];

interface Props {
  emulatorId: string;
  isRunning: boolean;
  sendKey: (key: string) => void;
}

export function SidePanel({ emulatorId, isRunning, sendKey }: Props) {
  const [tab, setTab] = useState<Tab>("logs");

  return (
    <aside className="flex h-full w-[520px] max-w-[45vw] shrink-0 flex-col border-l border-white/10 bg-zinc-900">
      {/* Tab bar */}
      <div className="flex shrink-0 border-b border-white/10">
        {TABS.map((t) => (
          <button
            key={t.id}
            onClick={() => setTab(t.id)}
            className={cn(
              "flex flex-1 flex-col items-center gap-1 py-2.5 text-[11px] transition-colors",
              tab === t.id
                ? "bg-white/5 text-white"
                : "text-zinc-500 hover:bg-white/5 hover:text-zinc-300"
            )}
          >
            {t.icon}
            {t.label}
          </button>
        ))}
      </div>

      {/* Active panel. Logs stays mounted so its WS stream isn't torn down on tab switch. */}
      <div className="min-h-0 flex-1">
        <div className={cn("h-full", tab === "logs" ? "block" : "hidden")}>
          <LogsPanel emulatorId={emulatorId} enabled={isRunning} />
        </div>
        {tab === "media" && <MediaPanel emulatorId={emulatorId} isRunning={isRunning} />}
        {tab === "camera" && <CameraPanel emulatorId={emulatorId} />}
        {tab === "controls" && (
          <ControlsPanel emulatorId={emulatorId} isRunning={isRunning} sendKey={sendKey} />
        )}
      </div>
    </aside>
  );
}
