"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { Wifi, WifiOff, Trash2, ArrowDown, Download, Search, X } from "lucide-react";
import { useLogcat } from "@/hooks/use-logcat";
import { exportLogcatUrl } from "@/lib/api";
import { cn } from "@/lib/utils";
import type { LogLine } from "@/types";

const LEVEL_COLOR: Record<string, string> = {
  V: "text-zinc-500",
  D: "text-blue-400",
  I: "text-green-400",
  W: "text-yellow-400",
  E: "text-red-400",
  F: "text-red-500 font-semibold",
};

type Preset = "all" | "errors" | "crashes" | "rn" | "console";

const PRESETS: { id: Preset; label: string }[] = [
  { id: "all", label: "All" },
  { id: "errors", label: "Errors" },
  { id: "crashes", label: "Crashes" },
  { id: "rn", label: "React Native" },
  { id: "console", label: "Console" },
];

function matchPreset(l: LogLine, p: Preset): boolean {
  const tag = (l.tag ?? "").toLowerCase();
  const msg = (l.message ?? "").toLowerCase();
  switch (p) {
    case "all":
      return true;
    case "errors":
      return l.level === "E" || l.level === "F";
    case "crashes":
      return (
        l.level === "F" ||
        tag === "androidruntime" ||
        msg.includes("fatal exception") ||
        msg.includes("beginning of crash") ||
        msg.includes("anr in ") ||
        msg.includes("tombstone") ||
        msg.includes("fatal signal") ||
        msg.includes("signal 11") ||
        msg.includes("signal 6")
      );
    case "rn":
      // React Native JS console + RN runtime tags (incl. Hermes engine)
      return tag.includes("reactnative") || tag.includes("hermes");
    case "console":
      // console.log from RN, and println/System.out|err from Kotlin/Java
      return (
        tag === "reactnativejs" ||
        tag === "system.out" ||
        tag === "system.err" ||
        tag === "stdout" ||
        tag === "stderr" ||
        tag === "chromium" ||
        tag.includes("console")
      );
  }
}

// keyword box: comma-separated terms, OR-matched against tag + message (case-insensitive)
function matchKeyword(l: LogLine, terms: string[]): boolean {
  if (terms.length === 0) return true;
  const hay = `${l.tag ?? ""} ${l.message ?? ""}`.toLowerCase();
  return terms.some((t) => hay.includes(t));
}

interface Props {
  emulatorId: string;
  enabled: boolean;
}

export function LogsPanel({ emulatorId, enabled }: Props) {
  // Stream everything; filter client-side so presets + keyword combine freely.
  const { lines, connected, error, clear, connect } = useLogcat(emulatorId, {});

  const [preset, setPreset] = useState<Preset>("all");
  const [keyword, setKeyword] = useState("");

  const terms = useMemo(
    () =>
      keyword
        .toLowerCase()
        .split(",")
        .map((t) => t.trim())
        .filter(Boolean),
    [keyword]
  );

  const filtered = useMemo(
    () => lines.filter((l) => matchPreset(l, preset) && matchKeyword(l, terms)),
    [lines, preset, terms]
  );

  const bottomRef = useRef<HTMLDivElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const [autoScroll, setAutoScroll] = useState(true);

  useEffect(() => {
    if (autoScroll) bottomRef.current?.scrollIntoView();
  }, [filtered, autoScroll]);

  const onScroll = () => {
    const el = containerRef.current;
    if (!el) return;
    setAutoScroll(el.scrollHeight - el.scrollTop - el.clientHeight < 40);
  };

  return (
    <div className="flex h-full flex-col">
      {/* Toolbar */}
      <div className="shrink-0 space-y-2 border-b border-white/10 px-3 py-2">
        {/* Preset chips */}
        <div className="flex flex-wrap gap-1">
          {PRESETS.map((p) => (
            <button
              key={p.id}
              onClick={() => setPreset(p.id)}
              className={cn(
                "rounded-full px-2 py-0.5 text-[11px] transition-colors",
                preset === p.id
                  ? "bg-primary text-primary-foreground"
                  : "bg-zinc-800 text-zinc-400 hover:bg-zinc-700 hover:text-zinc-200"
              )}
            >
              {p.label}
            </button>
          ))}
        </div>

        {/* Keyword search + status */}
        <div className="flex items-center gap-2">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute left-2 top-1/2 h-3 w-3 -translate-y-1/2 text-zinc-500" />
            <input
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder="Filter by keyword (comma = OR)"
              className="h-6 w-full rounded border border-white/10 bg-zinc-800 pl-6 pr-6 text-[11px] text-zinc-200 placeholder:text-zinc-600 focus:outline-none"
            />
            {keyword && (
              <button
                onClick={() => setKeyword("")}
                className="absolute right-1.5 top-1/2 -translate-y-1/2 text-zinc-500 hover:text-zinc-300"
              >
                <X className="h-3 w-3" />
              </button>
            )}
          </div>
          <span className="flex items-center gap-1 text-[11px]">
            {connected ? (
              <Wifi className="h-3 w-3 text-emerald-400" />
            ) : (
              <WifiOff className="h-3 w-3 text-zinc-500" />
            )}
          </span>
        </div>

        {/* Count + actions */}
        <div className="flex items-center gap-1">
          <span className="text-[11px] text-zinc-500">
            {filtered.length}
            {filtered.length !== lines.length && (
              <span className="text-zinc-600"> / {lines.length}</span>
            )}{" "}
            lines
          </span>
          <div className="ml-auto flex items-center gap-1">
            <button
              title="Jump to latest"
              onClick={() => {
                setAutoScroll(true);
                bottomRef.current?.scrollIntoView();
              }}
              className="rounded p-1 text-zinc-400 hover:bg-white/10 hover:text-white"
            >
              <ArrowDown className="h-3.5 w-3.5" />
            </button>
            <a href={exportLogcatUrl(emulatorId)} download title="Export full logcat">
              <button className="rounded p-1 text-zinc-400 hover:bg-white/10 hover:text-white">
                <Download className="h-3.5 w-3.5" />
              </button>
            </a>
            <button
              title="Clear"
              onClick={clear}
              className="rounded p-1 text-zinc-400 hover:bg-white/10 hover:text-red-400"
            >
              <Trash2 className="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      </div>

      {/* Log stream */}
      <div
        ref={containerRef}
        onScroll={onScroll}
        className="flex-1 overflow-y-auto bg-[#0b0b0b] p-2 font-mono text-[11px] leading-[1.4]"
      >
        {!enabled && (
          <p className="mt-6 text-center text-xs text-zinc-500">
            Start the emulator to stream logs.
          </p>
        )}
        {enabled && error && (
          <div className="mt-4 text-center">
            <p className="text-xs text-red-400">{error}</p>
            <button
              onClick={connect}
              className="mt-2 rounded border border-white/10 px-2 py-1 text-[11px] text-zinc-300 hover:bg-white/10"
            >
              Reconnect
            </button>
          </div>
        )}
        {enabled && !error && filtered.length === 0 && (
          <p className="mt-6 text-center text-xs text-zinc-500">
            {lines.length === 0
              ? connected
                ? "Waiting for log output…"
                : "Connecting…"
              : "No lines match the current filter."}
          </p>
        )}
        {filtered.map((line, i) => (
          <LogRow key={i} line={line} terms={terms} />
        ))}
        <div ref={bottomRef} />
      </div>
    </div>
  );
}

function LogRow({ line, terms }: { line: LogLine; terms: string[] }) {
  const ts = new Date(line.timestamp).toLocaleTimeString("en-US", {
    hour12: false,
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
  const color = LEVEL_COLOR[line.level] ?? "text-zinc-300";
  return (
    <div className={cn("flex gap-1.5 rounded px-1 py-px hover:bg-white/5", color)}>
      <span className="w-14 shrink-0 text-right tabular-nums text-zinc-600">{ts}</span>
      <span className="w-3 shrink-0 font-bold">{line.level}</span>
      <span className="w-20 shrink-0 truncate text-zinc-400">{line.tag}</span>
      <span className="flex-1 whitespace-pre-wrap break-all">
        {highlight(line.message, terms)}
      </span>
    </div>
  );
}

// Highlight matched keyword terms inside the message.
function highlight(message: string, terms: string[]): React.ReactNode {
  if (terms.length === 0) return message;
  const escaped = terms.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")).filter(Boolean);
  if (escaped.length === 0) return message;
  const re = new RegExp(`(${escaped.join("|")})`, "ig");
  const parts = message.split(re);
  return parts.map((part, i) =>
    terms.includes(part.toLowerCase()) ? (
      <mark key={i} className="bg-yellow-500/30 text-yellow-200">
        {part}
      </mark>
    ) : (
      <span key={i}>{part}</span>
    )
  );
}
