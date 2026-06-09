"use client";

import { useMemo } from "react";
import { Activity, Monitor, Clock, Calendar } from "lucide-react";
import { Header } from "@/components/layout/Header";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { useQuery } from "@tanstack/react-query";
import { useEmulators } from "@/hooks/use-emulators";
import { sessionsApi } from "@/lib/api";
import { formatDate, formatDuration } from "@/lib/utils";

export default function SessionsPage() {
  const { data: sessions, isLoading } = useQuery({
    queryKey: ["sessions"],
    queryFn: () => sessionsApi.list(),
    refetchInterval: 5000,
  });

  const { data: emulators } = useEmulators();

  // Build a lookup map from emulator id → name
  const emulatorName = useMemo(
    () => Object.fromEntries((emulators ?? []).map((e) => [e.id, e.name])),
    [emulators]
  );

  const active = (sessions ?? []).filter((s) => s.status === "active");
  const past = (sessions ?? []).filter((s) => s.status !== "active");

  return (
    <div className="flex h-full flex-col">
      <Header title="Sessions" />

      <div className="flex-1 overflow-y-auto p-6 space-y-6">
        {isLoading ? (
          <div className="space-y-2">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-16 rounded-lg bg-muted animate-pulse" />
            ))}
          </div>
        ) : (sessions ?? []).length === 0 ? (
          <div className="flex flex-col items-center justify-center h-40 gap-2">
            <Activity className="h-8 w-8 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">No sessions recorded yet</p>
            <p className="text-xs text-muted-foreground">
              Start an emulator to begin tracking sessions.
            </p>
          </div>
        ) : (
          <>
            {active.length > 0 && (
              <section>
                <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3">
                  Active ({active.length})
                </h2>
                <div className="space-y-2">
                  {active.map((s) => (
                    <SessionRow
                      key={s.id}
                      id={s.id}
                      emulatorName={emulatorName[s.emulator_id]}
                      status={s.status}
                      startedAt={s.started_at}
                      stoppedAt={s.stopped_at}
                      durationSeconds={s.duration_seconds}
                    />
                  ))}
                </div>
              </section>
            )}

            {past.length > 0 && (
              <section>
                <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3">
                  History ({past.length})
                </h2>
                <div className="space-y-2">
                  {past.map((s) => (
                    <SessionRow
                      key={s.id}
                      id={s.id}
                      emulatorName={emulatorName[s.emulator_id]}
                      status={s.status}
                      startedAt={s.started_at}
                      stoppedAt={s.stopped_at}
                      durationSeconds={s.duration_seconds}
                    />
                  ))}
                </div>
              </section>
            )}
          </>
        )}
      </div>
    </div>
  );
}

// ─── SessionRow ──────────────────────────────────────────────────────────────

function SessionRow({
  id,
  emulatorName,
  status,
  startedAt,
  stoppedAt,
  durationSeconds,
}: {
  id: string;
  emulatorName?: string;
  status: string;
  startedAt?: string;
  stoppedAt?: string;
  durationSeconds?: number;
}) {
  return (
    <Card className="hover:border-primary/30 transition-colors">
      <CardContent className="p-4">
        <div className="flex items-center gap-4">
          <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-muted">
            <Activity className="h-4 w-4 text-muted-foreground" />
          </div>

          <div className="flex-1 min-w-0 space-y-0.5">
            {/* Top row: emulator name + session id */}
            <div className="flex items-center gap-2">
              {emulatorName && (
                <div className="flex items-center gap-1 text-xs font-medium">
                  <Monitor className="h-3 w-3 text-muted-foreground" />
                  {emulatorName}
                </div>
              )}
              <span className="text-[10px] font-mono text-muted-foreground">
                {id.slice(0, 8)}…
              </span>
              <Badge
                variant={status === "active" ? "success" : "secondary"}
                className="text-[10px] py-0"
              >
                {status}
              </Badge>
            </div>

            {/* Bottom row: timestamps + duration */}
            <div className="flex items-center gap-3 text-xs text-muted-foreground">
              {startedAt && (
                <span className="flex items-center gap-1">
                  <Calendar className="h-3 w-3" />
                  {formatDate(startedAt)}
                </span>
              )}
              {durationSeconds != null && durationSeconds > 0 && (
                <span className="flex items-center gap-1">
                  <Clock className="h-3 w-3" />
                  {formatDuration(durationSeconds)}
                </span>
              )}
              {status === "active" && !durationSeconds && startedAt && (
                <span className="flex items-center gap-1 text-green-600 dark:text-green-400">
                  <span className="h-1.5 w-1.5 rounded-full bg-current animate-pulse" />
                  Live
                </span>
              )}
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
