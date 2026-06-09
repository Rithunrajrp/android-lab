"use client";

import { Play, Square, Trash2, Monitor, Cpu, MemoryStick, ScrollText, Camera, Video, VideoOff, Tv2 } from "lucide-react";
import Link from "next/link";
import { toast } from "sonner";
import { useState } from "react";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { EmulatorStatusBadge } from "@/components/profile/StatusBadge";
import { useStartEmulator, useStopEmulator, useDeleteEmulator, EMULATORS_KEY } from "@/hooks/use-emulators";
import { useWsEvent } from "@/hooks/use-websocket";
import { useCaptureScreenshot, useStartRecording, useStopRecording } from "@/hooks/use-recordings";
import { screenshotsApi } from "@/lib/api";
import { useQueryClient } from "@tanstack/react-query";
import type { Emulator, EmulatorMetrics } from "@/types";

interface Props {
  emulator: Emulator;
}

export function EmulatorCard({ emulator }: Props) {
  const { mutate: start, isPending: starting } = useStartEmulator();
  const { mutate: stop, isPending: stopping } = useStopEmulator();
  const { mutate: del, isPending: deleting } = useDeleteEmulator();
  const { mutate: captureScreenshot, isPending: capturing } = useCaptureScreenshot(emulator.id);
  const { mutate: startRecording, isPending: startingRec } = useStartRecording(emulator.id);
  const { mutate: stopRecording, isPending: stoppingRec } = useStopRecording(emulator.id);
  const qc = useQueryClient();

  const [metrics, setMetrics] = useState<EmulatorMetrics | null>(null);
  const [isRecording, setIsRecording] = useState(false);

  // Status change events → refresh list
  useWsEvent(
    "emulator.started",
    (payload: { emulator_id: string }) => {
      if (payload.emulator_id === emulator.id) {
        qc.invalidateQueries({ queryKey: EMULATORS_KEY });
        toast.success(`${emulator.name} started`);
      }
    },
    [emulator.id]
  );
  useWsEvent(
    "emulator.stopped",
    (payload: { emulator_id: string }) => {
      if (payload.emulator_id === emulator.id) {
        qc.invalidateQueries({ queryKey: EMULATORS_KEY });
        setMetrics(null);
        setIsRecording(false);
      }
    },
    [emulator.id]
  );
  useWsEvent(
    "recording.started",
    (payload: { emulator_id: string }) => {
      if (payload.emulator_id === emulator.id) setIsRecording(true);
    },
    [emulator.id]
  );
  useWsEvent(
    "recording.stopped",
    (payload: { emulator_id: string }) => {
      if (payload.emulator_id === emulator.id) setIsRecording(false);
    },
    [emulator.id]
  );
  useWsEvent(
    "emulator.failed",
    (payload: { emulator_id: string; error: string }) => {
      if (payload.emulator_id === emulator.id) {
        qc.invalidateQueries({ queryKey: EMULATORS_KEY });
        setMetrics(null);
        toast.error(`${emulator.name} failed: ${payload.error}`);
      }
    },
    [emulator.id]
  );

  // Live metrics push every 5 s
  useWsEvent(
    "emulator.metrics",
    (payload: EmulatorMetrics) => {
      if (payload.emulator_id === emulator.id) {
        setMetrics(payload);
      }
    },
    [emulator.id]
  );

  const isRunning = emulator.status === "running";
  const isBusy = emulator.status === "booting" || emulator.status === "creating";
  const isStopped = emulator.status === "stopped" || emulator.status === "failed";

  return (
    <Card className="group flex flex-col hover:border-primary/40 transition-colors">
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-muted">
              <Monitor className="h-4 w-4 text-muted-foreground" />
            </div>
            <div className="min-w-0">
              <CardTitle className="truncate text-sm">{emulator.name}</CardTitle>
              <p className="text-xs text-muted-foreground mt-0.5 font-mono">
                {emulator.avd_name}
              </p>
            </div>
          </div>
          <EmulatorStatusBadge status={emulator.status} />
        </div>
      </CardHeader>

      <CardContent className="pb-3 flex-1 space-y-2">
        {isRunning && emulator.serial_id && (
          <div className="space-y-1.5">
            <InfoRow
              icon={<Monitor className="h-3 w-3" />}
              label="Serial"
              value={emulator.serial_id}
              mono
            />
            <InfoRow
              icon={<Cpu className="h-3 w-3" />}
              label="Console"
              value={`:${emulator.console_port}`}
              mono
            />
            <InfoRow
              icon={<MemoryStick className="h-3 w-3" />}
              label="ADB"
              value={`:${emulator.adb_port}`}
              mono
            />
          </div>
        )}

        {/* Live metrics — populated by emulator.metrics WS events */}
        {isRunning && metrics && (
          <div className="rounded-md bg-muted/60 px-3 py-2 space-y-1.5">
            <MetricBar
              icon={<Cpu className="h-3 w-3" />}
              label="CPU"
              value={metrics.cpu_percent}
              max={100}
              unit="%"
              warn={70}
              danger={90}
            />
            <MetricBar
              icon={<MemoryStick className="h-3 w-3" />}
              label="RAM"
              value={metrics.ram_used_mb}
              max={metrics.ram_total_mb}
              unit="MB"
              warn={metrics.ram_total_mb * 0.7}
              danger={metrics.ram_total_mb * 0.9}
            />
          </div>
        )}

        {isBusy && (
          <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <span className="h-3 w-3 animate-spin rounded-full border border-current border-t-transparent" />
            {emulator.status === "booting" ? "Waiting for boot..." : "Provisioning AVD..."}
          </div>
        )}
        {isStopped && (
          <p className="text-xs text-muted-foreground">
            Emulator is not running. Start it to begin a session.
          </p>
        )}
      </CardContent>

      <CardFooter className="pt-0 gap-2">
        {isStopped && (
          <Button
            size="sm"
            className="flex-1"
            onClick={() => start({ id: emulator.id })}
            loading={starting}
          >
            <Play className="h-3.5 w-3.5" />
            Start
          </Button>
        )}
        {isRunning && (
          <>
            <Button size="sm" className="flex-1" asChild>
              <Link href={`/emulators/${emulator.id}/view`}>
                <Tv2 className="h-3.5 w-3.5" />
                View
              </Link>
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() => stop(emulator.id)}
              loading={stopping}
              title="Stop"
            >
              <Square className="h-3.5 w-3.5" />
            </Button>
            <Button
              size="sm"
              variant="ghost"
              title="Screenshot"
              loading={capturing}
              onClick={() =>
                captureScreenshot(undefined, {
                  onSuccess: (ss) => {
                    const a = document.createElement("a");
                    a.href = screenshotsApi.downloadUrl(emulator.id, ss.id);
                    a.download = ss.filename;
                    a.click();
                    toast.success("Screenshot saved");
                  },
                  onError: (e) => toast.error((e as Error).message),
                })
              }
            >
              <Camera className="h-3.5 w-3.5" />
            </Button>
            <Button
              size="sm"
              variant="ghost"
              title={isRecording ? "Stop recording" : "Start recording"}
              loading={startingRec || stoppingRec}
              className={isRecording ? "text-red-500 hover:text-red-600" : ""}
              onClick={() => {
                if (isRecording) {
                  stopRecording(undefined, {
                    onSuccess: () => toast.success("Recording saved"),
                    onError: (e) => toast.error((e as Error).message),
                  });
                } else {
                  startRecording(undefined, {
                    onSuccess: () => toast.success("Recording started"),
                    onError: (e) => toast.error((e as Error).message),
                  });
                }
              }}
            >
              {isRecording ? <VideoOff className="h-3.5 w-3.5" /> : <Video className="h-3.5 w-3.5" />}
            </Button>
            <Button size="sm" variant="ghost" asChild title="Logcat">
              <Link href={`/emulators/${emulator.id}/logcat`}>
                <ScrollText className="h-3.5 w-3.5" />
              </Link>
            </Button>
          </>
        )}
        {isBusy && (
          <Button size="sm" variant="outline" className="flex-1" disabled>
            <span className="h-3 w-3 animate-spin rounded-full border border-current border-t-transparent" />
            {emulator.status === "booting" ? "Booting" : "Creating"}
          </Button>
        )}
        {isStopped && (
          <Button
            size="sm"
            variant="ghost"
            className="text-destructive hover:text-destructive hover:bg-destructive/10"
            onClick={() =>
              del(emulator.id, {
                onSuccess: () => toast.success(`Deleted "${emulator.name}"`),
                onError: (e) => toast.error((e as Error).message),
              })
            }
            loading={deleting}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        )}
      </CardFooter>
    </Card>
  );
}

// ─── Sub-components ──────────────────────────────────────────────────────────

function InfoRow({
  icon,
  label,
  value,
  mono,
}: {
  icon: React.ReactNode;
  label: string;
  value: string | number | undefined;
  mono?: boolean;
}) {
  return (
    <div className="flex items-center gap-1.5">
      <span className="text-muted-foreground">{icon}</span>
      <span className="text-xs text-muted-foreground">{label}:</span>
      <span className={`text-xs font-medium ${mono ? "font-mono" : ""}`}>{value}</span>
    </div>
  );
}

function MetricBar({
  icon,
  label,
  value,
  max,
  unit,
  warn,
  danger,
}: {
  icon: React.ReactNode;
  label: string;
  value: number;
  max: number;
  unit: string;
  warn: number;
  danger: number;
}) {
  const pct = max > 0 ? Math.min(100, (value / max) * 100) : 0;
  const color =
    value >= danger
      ? "bg-red-500"
      : value >= warn
      ? "bg-yellow-500"
      : "bg-green-500";

  return (
    <div className="space-y-0.5">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-1 text-muted-foreground">
          {icon}
          <span className="text-[10px]">{label}</span>
        </div>
        <span className="text-[10px] font-mono font-medium">
          {unit === "%" ? `${value.toFixed(1)}%` : `${value} / ${max} ${unit}`}
        </span>
      </div>
      <div className="h-1 w-full rounded-full bg-muted">
        <div
          className={`h-full rounded-full transition-all duration-700 ${color}`}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}
