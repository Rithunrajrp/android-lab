"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Plus } from "lucide-react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  DialogFooter,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateEmulator } from "@/hooks/use-emulators";
import { useProfiles } from "@/hooks/use-profiles";
import { useQuery } from "@tanstack/react-query";
import { http } from "@/lib/api";
import type { ApiListResponse } from "@/types";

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

export function CreateEmulatorDialog() {
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState({ profile_id: "", name: "", system_image: "" });

  const { mutate, isPending } = useCreateEmulator();
  const { data: profiles } = useProfiles();
  const { data: systemImages } = useSystemImages();

  // Auto-select first available image when loaded
  const selectedImage = form.system_image ||
    (systemImages && systemImages.length > 0 ? systemImages[0].Package : "");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.profile_id || !form.name) {
      toast.error("Profile and name are required");
      return;
    }
    if (!selectedImage) {
      toast.error("No system image available — install one via Android Studio or sdkmanager");
      return;
    }
    mutate(
      { ...form, system_image: selectedImage },
      {
        onSuccess: (em) => {
          toast.success(`Emulator "${em.name}" is being provisioned…`);
          setOpen(false);
          setForm({ profile_id: "", name: "", system_image: "" });
        },
        onError: (e) => toast.error((e as Error).message),
      }
    );
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button size="sm">
          <Plus className="h-4 w-4" />
          New Emulator
        </Button>
      </DialogTrigger>

      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>Create Emulator</DialogTitle>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <Label>
              Device Profile <span className="text-destructive">*</span>
            </Label>
            <select
              className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              value={form.profile_id}
              onChange={(e) => setForm((f) => ({ ...f, profile_id: e.target.value }))}
              required
            >
              <option value="">Select a profile…</option>
              {(profiles ?? []).map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name} (Android {p.android_version})
                </option>
              ))}
            </select>
          </div>

          <div className="space-y-1.5">
            <Label>
              Emulator Name <span className="text-destructive">*</span>
            </Label>
            <Input
              placeholder="e.g. Pixel Test"
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              required
            />
          </div>

          <div className="space-y-1.5">
            <Label>System Image</Label>
            {systemImages && systemImages.length > 0 ? (
              <select
                className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-1 text-sm font-mono focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                value={selectedImage}
                onChange={(e) => setForm((f) => ({ ...f, system_image: e.target.value }))}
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

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" loading={isPending} disabled={!systemImages || systemImages.length === 0}>
              Create
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
