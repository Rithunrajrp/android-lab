"use client";

import { use, useEffect, useRef, useState } from "react";
import { ArrowLeft, Wifi, WifiOff, Trash2, ArrowDown, Download, Video } from "lucide-react";
import Link from "next/link";
import { Header } from "@/components/layout/Header";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Input } from "@/components/ui/input";
import { useLogcat } from "@/hooks/use-logcat";
import { exportLogcatUrl } from "@/lib/api";
import { cn } from "@/lib/utils";
import type { LogLine } from "@/types";

const LEVELS = ["V", "D", "I", "W", "E", "F"] as const;

const LEVEL_COLOR: Record<string, string> = {
  V: "text-muted-foreground",
  D: "text-blue-400",
  I: "text-green-400",
  W: "text-yellow-400",
  E: "text-red-400",
  F: "text-red-600 font-semibold",
};

const LEVEL_BADGE: Record<string, string> = {
  V: "bg-muted text-muted-foreground",
  D: "bg-blue-500/15 text-blue-400",
  I: "bg-green-500/15 text-green-400",
  W: "bg-yellow-500/15 text-yellow-400",
  E: "bg-red-500/15 text-red-400",
  F: "bg-red-700/20 text-red-600",
};

export default function LogcatPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);

  const [levelFilter, setLevelFilter] = useState("");
  const [tagFilter, setTagFilter] = useState("");
  const [tagInput, setTagInput] = useState("");
  const [autoScroll, setAutoScroll] = useState(true);

  const { lines, connected, error, clear, connect } = useLogcat(id, {
    level: levelFilter || undefined,
    tag: tagFilter || undefined,
  });

  const bottomRef = useRef<HTMLDivElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);

  // Auto-scroll to bottom when new lines arrive
  useEffect(() => {
    if (autoScroll && bottomRef.current) {
      bottomRef.current.scrollIntoView({ behavior: "smooth" });
    }
  }, [lines, autoScroll]);

  // Detect manual scroll-up to pause auto-scroll
  const handleScroll = () => {
    const el = containerRef.current;
    if (!el) return;
    const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
    setAutoScroll(atBottom);
  };

  const applyTag = () => {
    setTagFilter(tagInput.trim());
    connect(); // reconnect with new filter
  };

  const handleLevelChange = (val: string) => {
    setLevelFilter(val === "all" ? "" : val);
    connect();
  };

  return (
    <div className="flex h-full flex-col">
      <Header
        title={
          <div className="flex items-center gap-2">
            <Link
              href="/emulators"
              className="text-muted-foreground hover:text-foreground transition-colors"
            >
              <ArrowLeft className="h-4 w-4" />
            </Link>
            <span>Logcat</span>
            <span className="text-xs font-mono text-muted-foreground">{id.slice(0, 8)}…</span>
          </div>
        }
      />

      {/* Toolbar */}
      <div className="flex items-center gap-2 px-4 py-2 border-b border-border bg-muted/20 flex-wrap">
        {/* Connection status */}
        <div className="flex items-center gap-1.5 text-xs mr-2">
          {connected ? (
            <>
              <Wifi className="h-3.5 w-3.5 text-green-400" />
              <span className="text-green-400">Live</span>
            </>
          ) : (
            <>
              <WifiOff className="h-3.5 w-3.5 text-muted-foreground" />
              <span className="text-muted-foreground">Disconnected</span>
            </>
          )}
        </div>

        {/* Level filter */}
        <Select value={levelFilter || "all"} onValueChange={handleLevelChange}>
          <SelectTrigger className="h-7 w-24 text-xs">
            <SelectValue placeholder="Level" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All levels</SelectItem>
            {LEVELS.map((l) => (
              <SelectItem key={l} value={l}>
                {l}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        {/* Tag filter */}
        <form
          className="flex items-center gap-1"
          onSubmit={(e) => {
            e.preventDefault();
            applyTag();
          }}
        >
          <Input
            className="h-7 w-32 text-xs font-mono"
            placeholder="Tag filter"
            value={tagInput}
            onChange={(e) => setTagInput(e.target.value)}
          />
          <Button type="submit" size="sm" variant="secondary" className="h-7 text-xs px-2">
            Apply
          </Button>
          {tagFilter && (
            <Button
              type="button"
              size="sm"
              variant="ghost"
              className="h-7 text-xs px-2"
              onClick={() => {
                setTagInput("");
                setTagFilter("");
                connect();
              }}
            >
              Clear
            </Button>
          )}
        </form>

        <div className="ml-auto flex items-center gap-1.5">
          <span className="text-xs text-muted-foreground">{lines.length} lines</span>
          <Button
            size="sm"
            variant="ghost"
            className="h-7 text-xs px-2"
            onClick={() => {
              setAutoScroll(true);
              bottomRef.current?.scrollIntoView({ behavior: "smooth" });
            }}
          >
            <ArrowDown className="h-3.5 w-3.5" />
          </Button>
          <a href={exportLogcatUrl(id)} download>
            <Button size="sm" variant="ghost" className="h-7 text-xs px-2 gap-1" title="Export logcat">
              <Download className="h-3.5 w-3.5" />
              Export
            </Button>
          </a>
          <Button size="sm" variant="ghost" asChild className="h-7 text-xs px-2 gap-1" title="Recordings">
            <Link href={`/emulators/${id}/recordings`}>
              <Video className="h-3.5 w-3.5" />
            </Link>
          </Button>
          <Button
            size="sm"
            variant="ghost"
            className="h-7 text-xs px-2 text-destructive hover:text-destructive hover:bg-destructive/10"
            onClick={clear}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        </div>
      </div>

      {/* Error banner */}
      {error && (
        <div className="px-4 py-2 bg-destructive/15 text-destructive text-xs flex items-center gap-2">
          <span>{error}</span>
          <Button
            size="sm"
            variant="ghost"
            className="ml-auto h-6 text-xs px-2"
            onClick={connect}
          >
            Reconnect
          </Button>
        </div>
      )}

      {/* Log terminal */}
      <div
        ref={containerRef}
        onScroll={handleScroll}
        className="flex-1 overflow-y-auto bg-[#0d0d0d] font-mono text-xs leading-5 p-3 space-y-px"
      >
        {lines.length === 0 && !error && (
          <p className="text-muted-foreground text-center mt-8">
            {connected ? "Waiting for log output…" : "Connecting…"}
          </p>
        )}
        {lines.map((line, i) => (
          <LogRow key={i} line={line} />
        ))}
        <div ref={bottomRef} />
      </div>
    </div>
  );
}

function LogRow({ line }: { line: LogLine }) {
  const ts = new Date(line.timestamp).toLocaleTimeString("en-US", {
    hour12: false,
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });

  const color = LEVEL_COLOR[line.level] ?? "text-foreground";
  const badge = LEVEL_BADGE[line.level] ?? "bg-muted text-muted-foreground";

  return (
    <div className={cn("flex gap-2 items-start hover:bg-white/5 rounded px-1 py-px", color)}>
      <span className="shrink-0 text-muted-foreground/60 w-16 text-right tabular-nums">{ts}</span>
      <span className={cn("shrink-0 rounded px-1 text-[10px] font-semibold leading-5", badge)}>
        {line.level}
      </span>
      <span className="shrink-0 w-28 truncate text-muted-foreground/80 tabular-nums">
        {line.pid}/{line.tid}
      </span>
      <span className="shrink-0 w-24 truncate font-medium">{line.tag}</span>
      <span className="flex-1 break-all whitespace-pre-wrap">{line.message}</span>
    </div>
  );
}
