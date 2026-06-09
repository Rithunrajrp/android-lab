"use client";

import { Smartphone, Search } from "lucide-react";
import { useState } from "react";
import { Header } from "@/components/layout/Header";
import { ProfileCard } from "@/components/profile/ProfileCard";
import { CreateProfileDialog } from "@/components/profile/CreateProfileDialog";
import { Input } from "@/components/ui/input";
import { useProfiles } from "@/hooks/use-profiles";

export default function ProfilesPage() {
  const { data: profiles, isLoading, isError } = useProfiles();
  const [search, setSearch] = useState("");

  const filtered = (profiles ?? []).filter(
    (p) =>
      p.name.toLowerCase().includes(search.toLowerCase()) ||
      p.manufacturer.toLowerCase().includes(search.toLowerCase())
  );

  const defaults = filtered.filter((p) => p.is_default);
  const custom = filtered.filter((p) => !p.is_default);

  return (
    <div className="flex h-full flex-col">
      <Header title="Device Profiles" />

      <div className="flex-1 overflow-y-auto p-6 space-y-6">
        {/* Toolbar */}
        <div className="flex items-center justify-between gap-4">
          <div className="relative flex-1 max-w-xs">
            <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground" />
            <Input
              placeholder="Search profiles..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="pl-8 h-8 text-xs"
            />
          </div>
          <CreateProfileDialog />
        </div>

        {isLoading && (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="h-52 rounded-lg bg-muted animate-pulse" />
            ))}
          </div>
        )}

        {isError && (
          <div className="flex items-center justify-center h-40 rounded-lg border border-dashed border-destructive/50">
            <p className="text-sm text-destructive">Failed to load profiles. Is the backend running?</p>
          </div>
        )}

        {!isLoading && !isError && filtered.length === 0 && (
          <div className="flex flex-col items-center justify-center h-40 gap-2">
            <Smartphone className="h-8 w-8 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">
              {search ? "No profiles match your search" : "No device profiles yet"}
            </p>
          </div>
        )}

        {/* Default profiles */}
        {defaults.length > 0 && (
          <section>
            <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3">
              Built-in Profiles ({defaults.length})
            </h2>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              {defaults.map((p) => (
                <ProfileCard key={p.id} profile={p} />
              ))}
            </div>
          </section>
        )}

        {/* Custom profiles */}
        {custom.length > 0 && (
          <section>
            <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3">
              Custom Profiles ({custom.length})
            </h2>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              {custom.map((p) => (
                <ProfileCard key={p.id} profile={p} />
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}
