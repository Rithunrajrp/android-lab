"use client";

import { Monitor, Search } from "lucide-react";
import { useState } from "react";
import { Header } from "@/components/layout/Header";
import { EmulatorCard } from "@/components/emulator/EmulatorCard";
import { CreateEmulatorDialog } from "@/components/emulator/CreateEmulatorDialog";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { useEmulators } from "@/hooks/use-emulators";
import { useWebSocket } from "@/hooks/use-websocket";

export default function EmulatorsPage() {
  useWebSocket(); // ensure WS connection is alive
  const { data: emulators, isLoading, isError } = useEmulators();
  const [search, setSearch] = useState("");

  const filtered = (emulators ?? []).filter((e) =>
    e.name.toLowerCase().includes(search.toLowerCase())
  );

  const running = filtered.filter((e) => e.status === "running");
  const other = filtered.filter((e) => e.status !== "running");

  return (
    <div className="flex h-full flex-col">
      <Header title="Emulators" />

      <div className="flex-1 overflow-y-auto p-6 space-y-6">
        {/* Toolbar */}
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="relative">
              <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground" />
              <Input
                placeholder="Search emulators..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-8 h-8 text-xs w-56"
              />
            </div>
            {running.length > 0 && (
              <Badge variant="success" className="gap-1">
                <span className="h-1.5 w-1.5 rounded-full bg-current animate-pulse" />
                {running.length} Running
              </Badge>
            )}
          </div>
          <CreateEmulatorDialog />
        </div>

        {isLoading && (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            {Array.from({ length: 4 }).map((_, i) => (
              <div key={i} className="h-48 rounded-lg bg-muted animate-pulse" />
            ))}
          </div>
        )}

        {isError && (
          <div className="flex items-center justify-center h-40 rounded-lg border border-dashed border-destructive/50">
            <p className="text-sm text-destructive">
              Cannot reach backend. Is Android Lab running?
            </p>
          </div>
        )}

        {!isLoading && !isError && filtered.length === 0 && (
          <div className="flex flex-col items-center justify-center h-60 gap-3">
            <Monitor className="h-10 w-10 text-muted-foreground" />
            <div className="text-center">
              <p className="text-sm font-medium">No emulators</p>
              <p className="text-xs text-muted-foreground mt-1">
                Create your first emulator using the button above.
              </p>
            </div>
          </div>
        )}

        {running.length > 0 && (
          <section>
            <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3">
              Running ({running.length})
            </h2>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              {running.map((e) => (
                <EmulatorCard key={e.id} emulator={e} />
              ))}
            </div>
          </section>
        )}

        {other.length > 0 && (
          <section>
            <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3">
              Stopped / Creating ({other.length})
            </h2>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              {other.map((e) => (
                <EmulatorCard key={e.id} emulator={e} />
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}
