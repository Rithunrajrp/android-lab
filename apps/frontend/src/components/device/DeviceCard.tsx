"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import {
  Smartphone,
  Cpu,
  MemoryStick,
  HardDrive,
  BatteryCharging,
  Monitor,
  RefreshCw,
  Camera,
  Rocket,
  Play,
  Square,
  Tv2,
  ScrollText,
  Trash2,
} from "lucide-react";
import { useQuery } from "@tanstack/react-query";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  DialogFooter,
} from "@/components/ui/dialog";
import { EmulatorStatusBadge } from "@/components/profile/StatusBadge";
import { useLaunchDevice } from "@/hooks/use-devices";
import { useAPKs } from "@/hooks/use-apks";
import {
  useEmulators,
  useStartEmulator,
  useStopEmulator,
  useDeleteEmulator,
} from "@/hooks/use-emulators";
import { http } from "@/lib/api";
import type { ApiListResponse, Device } from "@/types";

interface Props {
  device: Device;
}

interface SystemImage {
  Package: string;
  APILevel: number;
  Tag: string;
  ABI: string;
  Installed: boolean;
}

function useSystemImages() {
  return useQuery({
    queryKey: ["system-images"],
    queryFn: async () => {
      const { data } = await http.get<ApiListResponse<SystemImage>>("/system-images");
      return data.data;
    },
    staleTime: 60_000,
  });
}

export function DeviceCard({ device }: Props) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState(device.name);
  const [systemImage, setSystemImage] = useState("");
  const [apkId, setApkId] = useState("");
  const [autoLaunch, setAutoLaunch] = useState(true);

  const { mutate: launch, isPending } = useLaunchDevice();
  const { data: systemImages } = useSystemImages();
  const { data: apks } = useAPKs();
  const { data: emulators } = useEmulators();

  const { mutate: start, isPending: starting } = useStartEmulator();
  const { mutate: stop, isPending: stopping } = useStopEmulator();
  const { mutate: del, isPending: deleting } = useDeleteEmulator();

  // This device's emulator(s), linked via the backing profile. Prefer an active
  // one; otherwise fall back to the most recently created.
  const deviceEmulators = (emulators ?? []).filter(
    (e) => device.profile_id && e.profile_id === device.profile_id
  );
  const emu =
    deviceEmulators.find((e) => ["running", "booting", "creating"].includes(e.status)) ??
    deviceEmulators[0];

  const isRunning = emu?.status === "running";
  const isBusy = emu?.status === "booting" || emu?.status === "creating";
  const isIdle = !emu || emu.status === "stopped" || emu.status === "failed";

  // Auto-select first available image when loaded
  const selectedImage =
    systemImage || (systemImages && systemImages.length > 0 ? systemImages[0].Package : "");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name) {
      toast.error("Emulator name is required");
      return;
    }
    if (!selectedImage) {
      toast.error("No system image available — install one via Android Studio or sdkmanager");
      return;
    }
    launch(
      {
        id: device.id,
        input: {
          name,
          system_image: selectedImage,
          ...(apkId ? { apk_id: apkId, auto_launch: autoLaunch } : {}),
        },
      },
      {
        onSuccess: (em) => {
          toast.success(
            apkId
              ? `"${em.name}" is provisioning — the app will install & launch once it boots`
              : `Emulator "${em.name}" is being provisioned…`
          );
          setOpen(false);
        },
        onError: (e) => toast.error((e as Error).message),
      }
    );
  };

  const hasCamera = !!(
    device.camera_rear_main ||
    device.camera_rear_ultrawide ||
    device.camera_rear_macro ||
    device.camera_front
  );

  return (
    <Card className="group flex flex-col hover:border-primary/40 transition-colors">
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10">
              <Smartphone className="h-4 w-4 text-primary" />
            </div>
            <div className="min-w-0">
              <CardTitle className="truncate text-sm">{device.name}</CardTitle>
              <p className="text-xs text-muted-foreground mt-0.5">
                {device.manufacturer}
                {device.model_code ? ` · ${device.model_code}` : ""}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-1 shrink-0">
            {emu ? (
              <EmulatorStatusBadge status={emu.status} />
            ) : (
              <Badge variant="outline" className="text-[10px] px-1.5 py-0 font-mono">
                API {device.api_level}
              </Badge>
            )}
          </div>
        </div>
      </CardHeader>

      <CardContent className="pb-3 flex-1">
        <div className="grid grid-cols-2 gap-x-4 gap-y-2">
          {device.display_size_inches > 0 && (
            <Spec
              icon={<Monitor className="h-3 w-3" />}
              label="Display"
              value={`${device.display_size_inches}"${device.display_type ? ` ${device.display_type}` : ""}`}
            />
          )}
          <Spec
            icon={<Smartphone className="h-3 w-3" />}
            label="Resolution"
            value={`${device.resolution_width}×${device.resolution_height}`}
          />
          {device.refresh_rate_hz > 0 && (
            <Spec
              icon={<RefreshCw className="h-3 w-3" />}
              label="Refresh"
              value={`${device.refresh_rate_hz} Hz`}
            />
          )}
          <Spec
            icon={<MemoryStick className="h-3 w-3" />}
            label="RAM"
            value={`${device.ram / 1024} GB`}
          />
          {device.storage > 0 && (
            <Spec
              icon={<HardDrive className="h-3 w-3" />}
              label="Storage"
              value={`${device.storage} GB`}
            />
          )}
          {device.chipset && (
            <Spec icon={<Cpu className="h-3 w-3" />} label="Chipset" value={device.chipset} />
          )}
          <Spec
            icon={<Smartphone className="h-3 w-3" />}
            label="Android"
            value={`${device.android_version}${device.one_ui_version ? ` · ${device.one_ui_version}` : ""}`}
          />
          {device.battery_mah > 0 && (
            <Spec
              icon={<BatteryCharging className="h-3 w-3" />}
              label="Battery"
              value={`${device.battery_mah} mAh${device.charging_watts ? ` · ${device.charging_watts}W` : ""}`}
            />
          )}
        </div>

        {/* Camera section */}
        {hasCamera && (
          <div className="mt-4 border-t border-border pt-3">
            <div className="flex items-center gap-1.5 mb-2">
              <Camera className="h-3.5 w-3.5 text-primary" />
              <span className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
                Cameras
              </span>
            </div>
            <div className="space-y-1">
              <CamRow label="Main" value={device.camera_rear_main} />
              <CamRow label="Ultrawide" value={device.camera_rear_ultrawide} />
              <CamRow label="Macro" value={device.camera_rear_macro} />
              <CamRow label="Front" value={device.camera_front} />
            </div>
            {device.video_modes && device.video_modes.length > 0 && (
              <div className="mt-2 flex flex-wrap gap-1">
                {device.video_modes.map((mode) => (
                  <span
                    key={mode}
                    className="rounded-md bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground"
                  >
                    {mode}
                  </span>
                ))}
              </div>
            )}
          </div>
        )}

        {/* Running session info */}
        {isRunning && emu?.serial_id && (
          <p className="mt-3 text-[11px] font-mono text-muted-foreground">
            {emu.serial_id} · console :{emu.console_port}
          </p>
        )}
        {isBusy && (
          <div className="mt-3 flex items-center gap-2 text-xs text-muted-foreground">
            <span className="h-3 w-3 animate-spin rounded-full border border-current border-t-transparent" />
            {emu?.status === "booting" ? "Booting…" : "Provisioning…"}
          </div>
        )}
      </CardContent>

      <CardFooter className="pt-0 gap-2">
        {/* Running → manage it */}
        {isRunning && (
          <>
            <Button size="sm" className="flex-1" asChild>
              <Link href={`/emulators/${emu!.id}/view`}>
                <Tv2 className="h-3.5 w-3.5" />
                View
              </Link>
            </Button>
            <Button size="sm" variant="ghost" asChild title="Logcat">
              <Link href={`/emulators/${emu!.id}/logcat`}>
                <ScrollText className="h-3.5 w-3.5" />
              </Link>
            </Button>
            <Button
              size="sm"
              variant="outline"
              title="Stop"
              loading={stopping}
              onClick={() => stop(emu!.id)}
            >
              <Square className="h-3.5 w-3.5" />
            </Button>
          </>
        )}

        {/* Booting / creating → disabled spinner */}
        {isBusy && (
          <Button size="sm" variant="outline" className="flex-1" disabled>
            <span className="h-3 w-3 animate-spin rounded-full border border-current border-t-transparent" />
            {emu?.status === "booting" ? "Booting" : "Creating"}
          </Button>
        )}

        {/* Idle with an existing emulator → start / delete */}
        {isIdle && emu && (
          <>
            <Button
              size="sm"
              className="flex-1"
              loading={starting}
              onClick={() =>
                start(
                  { id: emu.id },
                  { onError: (e) => toast.error((e as Error).message) }
                )
              }
            >
              <Play className="h-3.5 w-3.5" />
              Start
            </Button>
            <Button
              size="sm"
              variant="ghost"
              className="text-destructive hover:text-destructive hover:bg-destructive/10"
              title="Delete emulator"
              loading={deleting}
              onClick={() =>
                del(emu.id, {
                  onSuccess: () => toast.success(`Removed emulator for "${device.name}"`),
                  onError: (e) => toast.error((e as Error).message),
                })
              }
            >
              <Trash2 className="h-3.5 w-3.5" />
            </Button>
          </>
        )}

        {/* No emulator yet → launch & test */}
        {isIdle && !emu && (
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
              <Button size="sm" className="flex-1">
                <Rocket className="h-3.5 w-3.5" />
                Launch &amp; Test
              </Button>
            </DialogTrigger>

            <DialogContent className="max-w-md">
              <DialogHeader>
                <DialogTitle>Launch {device.name}</DialogTitle>
              </DialogHeader>

              <form onSubmit={handleSubmit} className="space-y-4">
                <div className="space-y-1.5">
                  <Label>
                    Emulator Name <span className="text-destructive">*</span>
                  </Label>
                  <Input
                    placeholder="e.g. Galaxy A36 Test"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    required
                  />
                </div>

                <div className="space-y-1.5">
                  <Label>System Image</Label>
                  {systemImages && systemImages.length > 0 ? (
                    <select
                      className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm font-mono focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                      value={selectedImage}
                      onChange={(e) => setSystemImage(e.target.value)}
                    >
                      {systemImages.map((img) => (
                        <option key={img.Package} value={img.Package}>
                          {img.Package}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <div className="rounded-md border border-destructive/50 bg-destructive/10 px-3 py-2 text-xs text-destructive">
                      No system images found. Install one via Android Studio SDK Manager or run{" "}
                      <code className="font-mono">sdkmanager &quot;system-images;android-34;google_apis;arm64-v8a&quot;</code>
                    </div>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label>App to install (optional)</Label>
                  <select
                    className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                    value={apkId}
                    onChange={(e) => setApkId(e.target.value)}
                  >
                    <option value="">None — just launch the emulator</option>
                    {apks?.map((apk) => (
                      <option key={apk.id} value={apk.id}>
                        {apk.app_name || apk.filename}
                        {apk.version_name ? ` (${apk.version_name})` : ""}
                      </option>
                    ))}
                  </select>
                  {(!apks || apks.length === 0) && (
                    <p className="text-[11px] text-muted-foreground">
                      No APKs uploaded yet — add one in the APK Manager to install it automatically.
                    </p>
                  )}
                </div>

                {apkId && (
                  <label className="flex items-center gap-2 text-xs text-muted-foreground">
                    <input
                      type="checkbox"
                      className="h-3.5 w-3.5 rounded border-input"
                      checked={autoLaunch}
                      onChange={(e) => setAutoLaunch(e.target.checked)}
                    />
                    Launch the app automatically after install
                  </label>
                )}

                <DialogFooter>
                  <Button type="button" variant="ghost" onClick={() => setOpen(false)}>
                    Cancel
                  </Button>
                  <Button
                    type="submit"
                    loading={isPending}
                    disabled={!systemImages || systemImages.length === 0}
                  >
                    Launch &amp; Test
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        )}
      </CardFooter>
    </Card>
  );
}

function Spec({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-center gap-1.5 min-w-0">
      <span className="text-muted-foreground shrink-0">{icon}</span>
      <span className="text-xs text-muted-foreground shrink-0">{label}:</span>
      <span className="text-xs font-medium truncate">{value}</span>
    </div>
  );
}

function CamRow({ label, value }: { label: string; value: string }) {
  if (!value) return null;
  return (
    <div className="flex items-center gap-1.5">
      <span className="text-xs text-muted-foreground w-16 shrink-0">{label}</span>
      <span className="text-xs font-medium truncate">{value}</span>
    </div>
  );
}
