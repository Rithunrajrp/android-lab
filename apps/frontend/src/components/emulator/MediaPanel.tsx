"use client";

import { useRef, useState } from "react";
import { toast } from "sonner";
import { UploadCloud, FileImage, FileVideo, FileAudio, File as FileIcon, Check } from "lucide-react";
import { Button } from "@/components/ui/button";
import { emulatorsApi } from "@/lib/api";
import type { PushedFile } from "@/types";

interface Props {
  emulatorId: string;
  isRunning: boolean;
}

const KINDS = ["image", "video", "audio", "other"] as const;
type Kind = (typeof KINDS)[number];

function detectKind(file: File): Kind {
  if (file.type.startsWith("image/")) return "image";
  if (file.type.startsWith("video/")) return "video";
  if (file.type.startsWith("audio/")) return "audio";
  return "other";
}

const KIND_ICON: Record<Kind, React.ReactNode> = {
  image: <FileImage className="h-4 w-4" />,
  video: <FileVideo className="h-4 w-4" />,
  audio: <FileAudio className="h-4 w-4" />,
  other: <FileIcon className="h-4 w-4" />,
};

const KIND_DEST: Record<Kind, string> = {
  image: "/sdcard/Pictures",
  video: "/sdcard/Movies",
  audio: "/sdcard/Music",
  other: "/sdcard/Download",
};

export function MediaPanel({ emulatorId, isRunning }: Props) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const [kind, setKind] = useState<Kind>("other");
  const [busy, setBusy] = useState(false);
  const [pushed, setPushed] = useState<PushedFile[]>([]);

  const pick = (f: File | null) => {
    if (!f) return;
    setFile(f);
    setKind(detectKind(f));
  };

  const push = async () => {
    if (!file) return;
    setBusy(true);
    try {
      const res = await emulatorsApi.pushFile(emulatorId, file, kind);
      setPushed((p) => [res, ...p]);
      toast.success(`Pushed to ${res.remote_path}`);
      setFile(null);
      if (inputRef.current) inputRef.current.value = "";
    } catch (e) {
      toast.error((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex h-full flex-col gap-3 overflow-y-auto p-3">
      <p className="text-[11px] leading-relaxed text-zinc-400">
        Upload media or files from your machine straight onto the device. Images, video and audio
        land in the gallery; everything else goes to Downloads.
      </p>

      {/* Drop / pick zone */}
      <label
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault();
          pick(e.dataTransfer.files?.[0] ?? null);
        }}
        className="flex cursor-pointer flex-col items-center gap-2 rounded-lg border border-dashed border-white/15 bg-zinc-800/50 px-4 py-6 text-center transition hover:border-white/30"
      >
        <UploadCloud className="h-6 w-6 text-zinc-400" />
        <span className="text-xs text-zinc-400">
          {file ? file.name : "Drop a file here or click to choose"}
        </span>
        <input
          ref={inputRef}
          type="file"
          className="hidden"
          onChange={(e) => pick(e.target.files?.[0] ?? null)}
        />
      </label>

      {file && (
        <div className="space-y-2 rounded-lg border border-white/10 bg-zinc-800/50 p-3">
          <div className="flex items-center gap-2 text-xs text-zinc-200">
            {KIND_ICON[kind]}
            <span className="truncate">{file.name}</span>
            <span className="ml-auto shrink-0 text-zinc-500">
              {(file.size / 1024 / 1024).toFixed(2)} MB
            </span>
          </div>
          <div className="flex items-center gap-2">
            <label className="text-[11px] text-zinc-400">Destination</label>
            <select
              value={kind}
              onChange={(e) => setKind(e.target.value as Kind)}
              className="h-7 flex-1 rounded border border-white/10 bg-zinc-900 px-2 text-[11px] text-zinc-200 focus:outline-none"
            >
              {KINDS.map((k) => (
                <option key={k} value={k}>
                  {k} → {KIND_DEST[k]}
                </option>
              ))}
            </select>
          </div>
          <Button size="sm" className="w-full" onClick={push} loading={busy} disabled={!isRunning}>
            Push to device
          </Button>
          {!isRunning && (
            <p className="text-[11px] text-amber-400">Start the emulator to push files.</p>
          )}
        </div>
      )}

      {pushed.length > 0 && (
        <div className="space-y-1">
          <p className="text-[11px] font-medium uppercase tracking-wide text-zinc-500">
            Pushed this session
          </p>
          {pushed.map((p, i) => (
            <div key={i} className="flex items-center gap-2 rounded px-1 py-1 text-[11px] text-zinc-300">
              <Check className="h-3 w-3 shrink-0 text-emerald-400" />
              <span className="truncate font-mono">{p.remote_path}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
