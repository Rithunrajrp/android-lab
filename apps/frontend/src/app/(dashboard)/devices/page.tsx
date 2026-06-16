"use client";

import { TabletSmartphone, Search } from "lucide-react";
import { useState } from "react";
import { Header } from "@/components/layout/Header";
import { DeviceCard } from "@/components/device/DeviceCard";
import { Input } from "@/components/ui/input";
import { useDevices } from "@/hooks/use-devices";

export default function DevicesPage() {
  const { data: devices, isLoading, isError } = useDevices();
  const [search, setSearch] = useState("");

  const filtered = (devices ?? []).filter(
    (d) =>
      d.name.toLowerCase().includes(search.toLowerCase()) ||
      d.manufacturer.toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className="flex h-full flex-col">
      <Header title="Devices" />

      <div className="flex-1 overflow-y-auto p-6 space-y-6">
        <p className="text-sm text-muted-foreground max-w-3xl">
          Replica devices are faithful copies of real physical phones with rich hardware and camera
          metadata. Launch one to provision an emulator, install your APK, and reproduce
          device-specific bugs.
        </p>

        {/* Toolbar */}
        <div className="flex items-center justify-between gap-4">
          <div className="relative flex-1 max-w-xs">
            <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground" />
            <Input
              placeholder="Search devices..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="pl-8 h-8 text-xs"
            />
          </div>
        </div>

        {isLoading && (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="h-80 rounded-lg bg-muted animate-pulse" />
            ))}
          </div>
        )}

        {isError && (
          <div className="flex items-center justify-center h-40 rounded-lg border border-dashed border-destructive/50">
            <p className="text-sm text-destructive">Failed to load devices. Is the backend running?</p>
          </div>
        )}

        {!isLoading && !isError && filtered.length === 0 && (
          <div className="flex flex-col items-center justify-center h-40 gap-2">
            <TabletSmartphone className="h-8 w-8 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">
              {search ? "No devices match your search" : "No devices yet"}
            </p>
          </div>
        )}

        {filtered.length > 0 && (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            {filtered.map((d) => (
              <DeviceCard key={d.id} device={d} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
