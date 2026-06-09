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
import { useCreateProfile } from "@/hooks/use-profiles";
import type { CreateProfileInput } from "@/types";

const DEFAULT: CreateProfileInput = {
  name: "",
  manufacturer: "",
  resolution_width: 1080,
  resolution_height: 2400,
  density: 420,
  ram: 4096,
  storage: 64,
  android_version: "14",
  api_level: 34,
  cpu_cores: 4,
  has_notch: false,
  orientation_support: ["portrait", "landscape"],
};

export function CreateProfileDialog() {
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState<CreateProfileInput>(DEFAULT);
  const { mutate, isPending } = useCreateProfile();

  const set = <K extends keyof CreateProfileInput>(key: K, value: CreateProfileInput[K]) =>
    setForm((f) => ({ ...f, [key]: value }));

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    mutate(form, {
      onSuccess: (p) => {
        toast.success(`Profile "${p.name}" created`);
        setOpen(false);
        setForm(DEFAULT);
      },
      onError: (e) => toast.error((e as Error).message),
    });
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button size="sm">
          <Plus className="h-4 w-4" />
          New Profile
        </Button>
      </DialogTrigger>

      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>Create Device Profile</DialogTitle>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Row label="Device Name" required>
            <Input
              placeholder="e.g. Samsung Galaxy S25"
              value={form.name}
              onChange={(e) => set("name", e.target.value)}
              required
            />
          </Row>

          <Row label="Manufacturer" required>
            <Input
              placeholder="e.g. Samsung"
              value={form.manufacturer}
              onChange={(e) => set("manufacturer", e.target.value)}
              required
            />
          </Row>

          <div className="grid grid-cols-2 gap-3">
            <Row label="Width (px)">
              <Input
                type="number"
                value={form.resolution_width}
                onChange={(e) => set("resolution_width", +e.target.value)}
                min={320}
              />
            </Row>
            <Row label="Height (px)">
              <Input
                type="number"
                value={form.resolution_height}
                onChange={(e) => set("resolution_height", +e.target.value)}
                min={480}
              />
            </Row>
            <Row label="Density (DPI)">
              <Input
                type="number"
                value={form.density}
                onChange={(e) => set("density", +e.target.value)}
                min={120}
              />
            </Row>
            <Row label="RAM (MB)">
              <Input
                type="number"
                value={form.ram}
                onChange={(e) => set("ram", +e.target.value)}
                min={512}
              />
            </Row>
            <Row label="Storage (GB)">
              <Input
                type="number"
                value={form.storage}
                onChange={(e) => set("storage", +e.target.value)}
                min={8}
              />
            </Row>
            <Row label="CPU Cores">
              <Input
                type="number"
                value={form.cpu_cores}
                onChange={(e) => set("cpu_cores", +e.target.value)}
                min={1}
                max={16}
              />
            </Row>
            <Row label="Android Version">
              <Input
                placeholder="14"
                value={form.android_version}
                onChange={(e) => set("android_version", e.target.value)}
              />
            </Row>
            <Row label="API Level">
              <Input
                type="number"
                value={form.api_level}
                onChange={(e) => set("api_level", +e.target.value)}
                min={21}
              />
            </Row>
          </div>

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" loading={isPending}>
              Create Profile
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function Row({
  label,
  children,
  required,
}: {
  label: string;
  children: React.ReactNode;
  required?: boolean;
}) {
  return (
    <div className="space-y-1.5">
      <Label>
        {label}
        {required && <span className="text-destructive ml-0.5">*</span>}
      </Label>
      {children}
    </div>
  );
}
