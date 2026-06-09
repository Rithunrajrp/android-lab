"use client";

import * as React from "react";
import { useTheme } from "next-themes";
import { Sun, Moon, Monitor, Wifi, WifiOff } from "lucide-react";
import { useEffect, useState } from "react";
import { wsClient } from "@/lib/websocket";

export function Header({ title }: { title?: React.ReactNode }) {
  const { theme, setTheme } = useTheme();
  const [mounted, setMounted] = useState(false);
  const [wsConnected, setWsConnected] = useState(false);

  useEffect(() => {
    setMounted(true);
    // Simple WS connectivity indicator
    const checkWs = () => {
      // @ts-expect-error accessing internal
      setWsConnected(wsClient.ws?.readyState === WebSocket.OPEN);
    };
    const interval = setInterval(checkWs, 2000);
    checkWs();
    return () => clearInterval(interval);
  }, []);

  const cycleTheme = () => {
    if (theme === "light") setTheme("dark");
    else if (theme === "dark") setTheme("system");
    else setTheme("light");
  };

  const ThemeIcon = theme === "light" ? Sun : theme === "dark" ? Moon : Monitor;

  return (
    <header className="flex h-14 shrink-0 items-center justify-between border-b border-border bg-card px-6">
      <div>
        {title && (
          typeof title === "string"
            ? <h1 className="text-sm font-semibold text-foreground">{title}</h1>
            : <div className="flex items-center text-sm font-semibold text-foreground">{title}</div>
        )}
      </div>

      <div className="flex items-center gap-3">
        {/* WS indicator */}
        <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
          {wsConnected ? (
            <>
              <Wifi className="h-3.5 w-3.5 text-green-500" />
              <span className="text-green-600 dark:text-green-400">Live</span>
            </>
          ) : (
            <>
              <WifiOff className="h-3.5 w-3.5" />
              <span>Offline</span>
            </>
          )}
        </div>

        {/* Theme toggle */}
        {mounted && (
          <button
            onClick={cycleTheme}
            className="flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground transition-colors"
            title={`Theme: ${theme}`}
          >
            <ThemeIcon className="h-4 w-4" />
          </button>
        )}
      </div>
    </header>
  );
}
