"use client";

import { useState } from "react";
import { SmartphoneNfc } from "lucide-react";
import { toast } from "sonner";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useEmulators } from "@/hooks/use-emulators";
import { useInstallAPK } from "@/hooks/use-apks";
import type { APK } from "@/types";

interface Props {
  apk: APK;
  open: boolean;
  onClose: () => void;
}

export function InstallAPKDialog({ apk, open, onClose }: Props) {
  const { data: emulators } = useEmulators();
  const { mutate: install, isPending } = useInstallAPK();
  const [emulatorId, setEmulatorId] = useState("");

  const running = (emulators ?? []).filter((e) => e.status === "running");

  const handleInstall = () => {
    if (!emulatorId) return;
    install(
      { apkId: apk.id, emulatorId },
      {
        onSuccess: () => {
          toast.success(`Installed ${apk.app_name || apk.filename}`);
          setEmulatorId("");
          onClose();
        },
        onError: (e) => toast.error((e as Error).message),
      }
    );
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(v) => {
        if (!v) {
          setEmulatorId("");
          onClose();
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Install APK</DialogTitle>
          <DialogDescription>
            Select a running emulator to install{" "}
            <span className="font-medium">{apk.app_name || apk.filename}</span> onto.
          </DialogDescription>
        </DialogHeader>

        <div className="py-2 space-y-3">
          {running.length === 0 ? (
            <div className="flex flex-col items-center gap-2 py-6 text-center">
              <SmartphoneNfc className="h-8 w-8 text-muted-foreground" />
              <p className="text-sm text-muted-foreground">No running emulators</p>
              <p className="text-xs text-muted-foreground">
                Start an emulator from the Emulators page first.
              </p>
            </div>
          ) : (
            <Select value={emulatorId} onValueChange={setEmulatorId}>
              <SelectTrigger>
                <SelectValue placeholder="Choose emulator…" />
              </SelectTrigger>
              <SelectContent>
                {running.map((e) => (
                  <SelectItem key={e.id} value={e.id}>
                    <span className="font-medium">{e.name}</span>
                    {e.serial_id && (
                      <span className="ml-2 text-xs text-muted-foreground font-mono">
                        {e.serial_id}
                      </span>
                    )}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={isPending}>
            Cancel
          </Button>
          <Button
            onClick={handleInstall}
            disabled={!emulatorId || isPending || running.length === 0}
            loading={isPending}
          >
            Install
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
