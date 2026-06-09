"use client";

import { useState, useCallback } from "react";
import { Package, Upload, Trash2, Smartphone } from "lucide-react";
import { toast } from "sonner";
import { Header } from "@/components/layout/Header";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { useAPKs, useUploadAPK, useDeleteAPK } from "@/hooks/use-apks";
import { InstallAPKDialog } from "@/components/apk/InstallAPKDialog";
import { formatBytes, formatDate } from "@/lib/utils";
import type { APK } from "@/types";

export default function APKsPage() {
  const { data: apks, isLoading } = useAPKs();
  const { mutate: upload, isPending: uploading } = useUploadAPK();
  const { mutate: deleteAPK, isPending: deleting } = useDeleteAPK();
  const [dragOver, setDragOver] = useState(false);
  const [uploadProgress, setUploadProgress] = useState<number | null>(null);
  const [installTarget, setInstallTarget] = useState<APK | null>(null);

  const handleFile = useCallback(
    (file: File) => {
      if (!file.name.endsWith(".apk")) {
        toast.error("Only .apk files are accepted");
        return;
      }
      setUploadProgress(0);
      upload(
        {
          file,
          onProgress: (pct) => setUploadProgress(pct),
        },
        {
          onSuccess: (apk) => {
            toast.success(`Uploaded: ${apk.filename}`);
            setUploadProgress(null);
          },
          onError: (e) => {
            toast.error((e as Error).message);
            setUploadProgress(null);
          },
        }
      );
    },
    [upload]
  );

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file) handleFile(file);
  };

  return (
    <div className="flex h-full flex-col">
      <Header title="APK Manager" />

      <div className="flex-1 overflow-y-auto p-6 space-y-6">
        {/* Drop zone */}
        <div
          className={`relative flex flex-col items-center justify-center gap-3 rounded-lg border-2 border-dashed p-10 transition-colors cursor-pointer
            ${dragOver ? "border-primary bg-primary/5" : "border-border hover:border-primary/50 hover:bg-muted/30"}`}
          onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
          onDragLeave={() => setDragOver(false)}
          onDrop={handleDrop}
          onClick={() => document.getElementById("apk-file-input")?.click()}
        >
          <input
            id="apk-file-input"
            type="file"
            accept=".apk"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) handleFile(f);
              e.target.value = "";
            }}
          />
          <div className="flex h-12 w-12 items-center justify-center rounded-full bg-muted">
            <Upload className="h-5 w-5 text-muted-foreground" />
          </div>
          <div className="text-center">
            <p className="text-sm font-medium">Drop APK here or click to browse</p>
            <p className="text-xs text-muted-foreground mt-1">
              Supports Android APK files (.apk)
            </p>
          </div>
          {uploading && uploadProgress !== null && (
            <div className="w-full max-w-xs">
              <div className="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                <div
                  className="h-full bg-primary rounded-full transition-all duration-150"
                  style={{ width: `${uploadProgress}%` }}
                />
              </div>
              <p className="text-xs text-center text-muted-foreground mt-1">
                {uploadProgress}% uploaded
              </p>
            </div>
          )}
        </div>

        {/* APK list */}
        {isLoading ? (
          <div className="space-y-2">
            {Array.from({ length: 3 }).map((_, i) => (
              <div key={i} className="h-16 rounded-lg bg-muted animate-pulse" />
            ))}
          </div>
        ) : (apks ?? []).length === 0 ? (
          <div className="flex flex-col items-center justify-center h-32 gap-2">
            <Package className="h-7 w-7 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">No APKs uploaded yet</p>
          </div>
        ) : (
          <div className="space-y-2">
            <h2 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              Uploaded APKs ({apks?.length})
            </h2>
            {(apks ?? []).map((apk) => (
              <Card key={apk.id} className="hover:border-primary/30 transition-colors">
                <CardContent className="p-4">
                  <div className="flex items-center gap-4">
                    <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-muted">
                      <Package className="h-4 w-4 text-muted-foreground" />
                    </div>

                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2">
                        <p className="text-sm font-medium truncate">{apk.app_name || apk.filename}</p>
                        {apk.version_name && (
                          <Badge variant="outline" className="text-[10px] px-1.5 shrink-0">
                            v{apk.version_name}
                          </Badge>
                        )}
                      </div>
                      <div className="flex items-center gap-3 mt-0.5">
                        <span className="text-xs text-muted-foreground font-mono truncate">
                          {apk.package_name}
                        </span>
                        <span className="text-xs text-muted-foreground">
                          {formatBytes(apk.size_bytes)}
                        </span>
                        {apk.min_sdk > 0 && (
                          <span className="text-xs text-muted-foreground">
                            API {apk.min_sdk}+
                          </span>
                        )}
                        <span className="text-xs text-muted-foreground">
                          {formatDate(apk.created_at)}
                        </span>
                      </div>
                    </div>

                    <div className="flex items-center gap-1 shrink-0">
                      <Button
                        size="sm"
                        variant="ghost"
                        className="h-7 px-2 text-xs gap-1"
                        onClick={() => setInstallTarget(apk)}
                        title="Install on emulator"
                      >
                        <Smartphone className="h-3.5 w-3.5" />
                        Install
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        className="text-destructive hover:text-destructive hover:bg-destructive/10 h-7 w-7 p-0"
                        onClick={() =>
                          deleteAPK(apk.id, {
                            onSuccess: () => toast.success(`Deleted ${apk.filename}`),
                            onError: (e) => toast.error((e as Error).message),
                          })
                        }
                        loading={deleting}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>

      {installTarget && (
        <InstallAPKDialog
          apk={installTarget}
          open={true}
          onClose={() => setInstallTarget(null)}
        />
      )}
    </div>
  );
}
