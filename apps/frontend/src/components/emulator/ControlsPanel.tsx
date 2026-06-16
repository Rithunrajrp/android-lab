"use client";

import { useRef, useState } from "react";
import { toast } from "sonner";
import {
  Home,
  ChevronLeft,
  AppWindow,
  Volume2,
  VolumeX,
  RotateCcw,
  Power,
  Camera as CameraIcon,
  Send,
  Keyboard as KeyboardIcon,
  X,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useCaptureScreenshot } from "@/hooks/use-recordings";
import { emulatorsApi, screenshotsApi } from "@/lib/api";

const KEY = {
  home: "Home",
  back: "GoBack",
  recent: "AppSwitch",
  volumeUp: "AudioVolumeUp",
  volumeDown: "AudioVolumeDown",
  power: "Power",
  rotate: "RotateCCW",
} as const;

// Android keycodes for keys that aren't single printable characters.
const ANDROID_KEYCODE: Record<string, number> = {
  Enter: 66,
  Backspace: 67,
  Tab: 61,
  Escape: 111,
  ArrowUp: 19,
  ArrowDown: 20,
  ArrowLeft: 21,
  ArrowRight: 22,
  Delete: 112,
  Home: 122,
  End: 123,
};
const KEYCODE_SPACE = 62;

interface Props {
  emulatorId: string;
  isRunning: boolean;
  sendKey: (key: string) => void;
}

export function ControlsPanel({ emulatorId, isRunning, sendKey }: Props) {
  const [text, setText] = useState("");
  const [kbText, setKbText] = useState("");
  const captureRef = useRef<HTMLInputElement>(null);
  const { mutate: capture, isPending: capturing } = useCaptureScreenshot(emulatorId);

  const sendText = async () => {
    if (!text.trim()) return;
    try {
      await emulatorsApi.sendInput(emulatorId, { type: "text", text });
      toast.success("Text sent");
      setText("");
    } catch (e) {
      toast.error((e as Error).message);
    }
  };

  // ─── Live keyboard ──────────────────────────────────────────────────────────
  const sendKeyCode = (code: number) =>
    emulatorsApi
      .sendInput(emulatorId, { type: "keyevent", key_code: code })
      .catch((e) => toast.error((e as Error).message));

  const sendChar = (ch: string) =>
    emulatorsApi
      .sendInput(emulatorId, { type: "text", text: ch })
      .catch((e) => toast.error((e as Error).message));

  // Forward each physical keystroke to the device. We allow the default action
  // for most keys so the capture field also mirrors what you type; only Enter
  // and Tab are intercepted (so they don't submit/move focus).
  const onCaptureKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (!isRunning) return;
    // Let browser/OS shortcuts (copy, paste, select-all, devtools…) pass through.
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const k = e.key;
    if (k === "Enter") {
      e.preventDefault();
      sendKeyCode(ANDROID_KEYCODE.Enter);
    } else if (k === "Tab") {
      e.preventDefault();
      sendKeyCode(ANDROID_KEYCODE.Tab);
    } else if (k === " ") {
      sendKeyCode(KEYCODE_SPACE); // default also types a space into the field
    } else if (k in ANDROID_KEYCODE) {
      sendKeyCode(ANDROID_KEYCODE[k]); // backspace/arrows/del — default edits the field
    } else if (k.length === 1) {
      sendChar(k); // default also inserts the char into the field
    }
  };

  // Forward pasted text to the device (the field receives it via default action).
  const onCapturePaste = (e: React.ClipboardEvent<HTMLInputElement>) => {
    if (!isRunning) return;
    const pasted = e.clipboardData.getData("text");
    if (pasted) sendChar(pasted);
  };

  const tapKey = (code: number, mutate?: (t: string) => string) => {
    sendKeyCode(code);
    if (mutate) setKbText(mutate);
    captureRef.current?.focus();
  };

  return (
    <div className="flex h-full flex-col gap-4 overflow-y-auto p-3">
      {/* Navigation */}
      <Section title="Navigation">
        <div className="grid grid-cols-3 gap-2">
          <Key icon={<ChevronLeft className="h-4 w-4" />} label="Back" onClick={() => sendKey(KEY.back)} disabled={!isRunning} />
          <Key icon={<Home className="h-4 w-4" />} label="Home" onClick={() => sendKey(KEY.home)} disabled={!isRunning} />
          <Key icon={<AppWindow className="h-4 w-4" />} label="Recents" onClick={() => sendKey(KEY.recent)} disabled={!isRunning} />
        </div>
      </Section>

      {/* Hardware keys */}
      <Section title="Hardware keys">
        <div className="grid grid-cols-3 gap-2">
          <Key icon={<Volume2 className="h-4 w-4" />} label="Vol +" onClick={() => sendKey(KEY.volumeUp)} disabled={!isRunning} />
          <Key icon={<VolumeX className="h-4 w-4" />} label="Vol –" onClick={() => sendKey(KEY.volumeDown)} disabled={!isRunning} />
          <Key icon={<Power className="h-4 w-4" />} label="Power" onClick={() => sendKey(KEY.power)} disabled={!isRunning} />
          <Key icon={<RotateCcw className="h-4 w-4" />} label="Rotate" onClick={() => sendKey(KEY.rotate)} disabled={!isRunning} />
        </div>
      </Section>

      {/* Live keyboard — forwards your physical keystrokes to the device */}
      <Section title="Keyboard">
        <div className="space-y-2">
          <div className="relative">
            <KeyboardIcon className="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-zinc-500" />
            <input
              ref={captureRef}
              value={kbText}
              onChange={(e) => setKbText(e.target.value)}
              onKeyDown={onCaptureKeyDown}
              onPaste={onCapturePaste}
              disabled={!isRunning}
              placeholder="Click here, then type"
              className="h-9 w-full rounded-md border border-white/10 bg-zinc-800 pl-7 pr-7 text-xs text-zinc-200 placeholder:text-zinc-500 focus:border-primary/60 focus:outline-none focus:ring-1 focus:ring-primary/40 disabled:opacity-40"
            />
            {kbText && (
              <button
                onClick={() => {
                  setKbText("");
                  captureRef.current?.focus();
                }}
                title="Clear mirror (does not clear the device field)"
                className="absolute right-2 top-1/2 -translate-y-1/2 text-zinc-500 hover:text-zinc-300"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            )}
          </div>
          <p className="text-[10px] leading-relaxed text-zinc-500">
            Focus this field and type on your real keyboard — each key is sent to the device&apos;s
            focused input.
          </p>
          <div className="grid grid-cols-4 gap-1.5">
            <KeyCap label="⌫ Bksp" onClick={() => tapKey(ANDROID_KEYCODE.Backspace, (t) => t.slice(0, -1))} disabled={!isRunning} />
            <KeyCap label="↵ Enter" onClick={() => tapKey(ANDROID_KEYCODE.Enter)} disabled={!isRunning} />
            <KeyCap label="Space" onClick={() => tapKey(KEYCODE_SPACE, (t) => t + " ")} disabled={!isRunning} />
            <KeyCap label="Tab" onClick={() => tapKey(ANDROID_KEYCODE.Tab)} disabled={!isRunning} />
            <KeyCap label="←" onClick={() => tapKey(ANDROID_KEYCODE.ArrowLeft)} disabled={!isRunning} />
            <KeyCap label="↑" onClick={() => tapKey(ANDROID_KEYCODE.ArrowUp)} disabled={!isRunning} />
            <KeyCap label="↓" onClick={() => tapKey(ANDROID_KEYCODE.ArrowDown)} disabled={!isRunning} />
            <KeyCap label="→" onClick={() => tapKey(ANDROID_KEYCODE.ArrowRight)} disabled={!isRunning} />
          </div>
        </div>
      </Section>

      {/* Bulk text — paste or type a whole string, then send */}
      <Section title="Send text">
        <form
          className="flex items-center gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            sendText();
          }}
        >
          <Input
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="Type to send to focused field…"
            className="h-8 bg-zinc-800 text-xs"
            disabled={!isRunning}
          />
          <Button type="submit" size="sm" disabled={!isRunning || !text.trim()}>
            <Send className="h-3.5 w-3.5" />
          </Button>
        </form>
      </Section>

      {/* Capture */}
      <Section title="Capture">
        <Button
          size="sm"
          variant="secondary"
          className="w-full"
          disabled={!isRunning}
          loading={capturing}
          onClick={() =>
            capture(undefined, {
              onSuccess: (ss) => {
                const a = document.createElement("a");
                a.href = screenshotsApi.downloadUrl(emulatorId, ss.id);
                a.download = ss.filename;
                a.click();
                toast.success("Screenshot saved");
              },
              onError: (e) => toast.error((e as Error).message),
            })
          }
        >
          <CameraIcon className="h-3.5 w-3.5" />
          Screenshot
        </Button>
      </Section>

      {!isRunning && (
        <p className="text-[11px] text-amber-400">Controls are available once the emulator is running.</p>
      )}
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="space-y-2">
      <p className="text-[11px] font-medium uppercase tracking-wide text-zinc-500">{title}</p>
      {children}
    </div>
  );
}

function KeyCap({
  label,
  onClick,
  disabled,
}: {
  label: string;
  onClick: () => void;
  disabled?: boolean;
}) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      className="rounded-md border border-white/10 bg-zinc-800 px-1 py-1.5 text-[11px] text-zinc-300 transition hover:border-zinc-500 hover:bg-zinc-700 hover:text-white active:scale-95 disabled:opacity-40 disabled:hover:bg-zinc-800"
    >
      {label}
    </button>
  );
}

function Key({
  icon,
  label,
  onClick,
  disabled,
}: {
  icon: React.ReactNode;
  label: string;
  onClick: () => void;
  disabled?: boolean;
}) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      title={label}
      className="flex flex-col items-center gap-1 rounded-lg border border-white/10 bg-zinc-800 p-2.5 text-zinc-300 transition hover:border-zinc-500 hover:bg-zinc-700 hover:text-white active:scale-95 disabled:opacity-40 disabled:hover:bg-zinc-800"
    >
      {icon}
      <span className="text-[10px] leading-none">{label}</span>
    </button>
  );
}
