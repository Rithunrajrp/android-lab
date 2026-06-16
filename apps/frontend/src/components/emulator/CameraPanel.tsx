"use client";

import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { Camera, CameraOff, Video, Cpu, ImageIcon, Ban } from "lucide-react";
import { Button } from "@/components/ui/button";
import { emulatorsApi } from "@/lib/api";
import type { CameraSource } from "@/types";

interface Props {
  emulatorId: string;
}

const SOURCES: { id: CameraSource; label: string; icon: React.ReactNode; hint: string }[] = [
  { id: "system", label: "System camera", icon: <Video className="h-4 w-4" />, hint: "Use this computer's webcam as the device camera" },
  { id: "virtualscene", label: "Virtual scene", icon: <ImageIcon className="h-4 w-4" />, hint: "Emulator's built-in 3D scene" },
  { id: "emulated", label: "Emulated", icon: <Cpu className="h-4 w-4" />, hint: "Synthetic animated test pattern" },
  { id: "none", label: "Off", icon: <Ban className="h-4 w-4" />, hint: "No camera" },
];

export function CameraPanel({ emulatorId }: Props) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const [previewing, setPreviewing] = useState(false);
  const [devices, setDevices] = useState<MediaDeviceInfo[]>([]);
  const [deviceId, setDeviceId] = useState("");
  const [applying, setApplying] = useState<CameraSource | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);

  // Stop the host webcam preview on unmount.
  useEffect(() => {
    return () => streamRef.current?.getTracks().forEach((t) => t.stop());
  }, []);

  const startPreview = async (id?: string) => {
    setPreviewError(null);
    if (!navigator.mediaDevices?.getUserMedia) {
      setPreviewError("Camera API unavailable (needs HTTPS or localhost).");
      return;
    }
    try {
      streamRef.current?.getTracks().forEach((t) => t.stop());
      const stream = await navigator.mediaDevices.getUserMedia({
        video: id ? { deviceId: { exact: id } } : true,
        audio: false,
      });
      streamRef.current = stream;
      if (videoRef.current) videoRef.current.srcObject = stream;
      setPreviewing(true);
      // Labels only populate after permission is granted.
      const list = (await navigator.mediaDevices.enumerateDevices()).filter(
        (d) => d.kind === "videoinput"
      );
      setDevices(list);
      if (!deviceId && list[0]) setDeviceId(list[0].deviceId);
    } catch (e) {
      setPreviewError((e as Error).message || "Could not access camera");
      setPreviewing(false);
    }
  };

  const stopPreview = () => {
    streamRef.current?.getTracks().forEach((t) => t.stop());
    streamRef.current = null;
    if (videoRef.current) videoRef.current.srcObject = null;
    setPreviewing(false);
  };

  const applySource = async (source: CameraSource) => {
    setApplying(source);
    try {
      await emulatorsApi.setCamera(emulatorId, source);
      toast.success(
        source === "system"
          ? "Device camera set to your system webcam — emulator is restarting…"
          : `Device camera set to "${source}" — emulator is restarting…`
      );
    } catch (e) {
      toast.error((e as Error).message);
    } finally {
      setApplying(null);
    }
  };

  return (
    <div className="flex h-full flex-col gap-3 overflow-y-auto p-3">
      <p className="text-[11px] leading-relaxed text-zinc-400">
        Point the device camera at your computer&apos;s webcam. The preview below is your host
        camera; choosing <span className="text-zinc-200">System camera</span> makes the simulated
        device use that same camera. The emulator restarts to apply it.
      </p>

      {/* Host webcam preview */}
      <div className="overflow-hidden rounded-lg border border-white/10 bg-black">
        <video
          ref={videoRef}
          autoPlay
          playsInline
          muted
          className="aspect-video w-full bg-black object-cover"
        />
      </div>

      <div className="flex items-center gap-2">
        {!previewing ? (
          <Button size="sm" variant="secondary" className="flex-1" onClick={() => startPreview(deviceId)}>
            <Camera className="h-3.5 w-3.5" />
            Preview webcam
          </Button>
        ) : (
          <Button size="sm" variant="outline" className="flex-1" onClick={stopPreview}>
            <CameraOff className="h-3.5 w-3.5" />
            Stop preview
          </Button>
        )}
      </div>

      {devices.length > 1 && (
        <select
          value={deviceId}
          onChange={(e) => {
            setDeviceId(e.target.value);
            if (previewing) startPreview(e.target.value);
          }}
          className="h-7 rounded border border-white/10 bg-zinc-800 px-2 text-[11px] text-zinc-200 focus:outline-none"
        >
          {devices.map((d, i) => (
            <option key={d.deviceId} value={d.deviceId}>
              {d.label || `Camera ${i + 1}`}
            </option>
          ))}
        </select>
      )}

      {previewError && <p className="text-[11px] text-amber-400">{previewError}</p>}

      {/* Device camera source */}
      <div className="mt-1 space-y-1.5">
        <p className="text-[11px] font-medium uppercase tracking-wide text-zinc-500">
          Device camera source
        </p>
        {SOURCES.map((s) => (
          <button
            key={s.id}
            onClick={() => applySource(s.id)}
            disabled={applying !== null}
            className="flex w-full items-center gap-2.5 rounded-lg border border-white/10 bg-zinc-800/50 px-3 py-2 text-left transition hover:border-white/25 disabled:opacity-50"
          >
            <span className="text-zinc-300">{s.icon}</span>
            <span className="min-w-0">
              <span className="block text-xs text-zinc-100">{s.label}</span>
              <span className="block text-[10px] text-zinc-500">{s.hint}</span>
            </span>
            {applying === s.id && (
              <span className="ml-auto h-3 w-3 shrink-0 animate-spin rounded-full border border-zinc-400 border-t-transparent" />
            )}
          </button>
        ))}
        <p className="text-[10px] text-zinc-600">
          Tip: launching the device already enables a camera. Switch to System camera to feed the
          real webcam into apps under test.
        </p>
      </div>
    </div>
  );
}
