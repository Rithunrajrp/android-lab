import type { WsEvent, WsEventType } from "@/types";

type Listener<T = unknown> = (payload: T) => void;

class WebSocketClient {
  private ws: WebSocket | null = null;
  private listeners = new Map<WsEventType, Set<Listener>>();
  private reconnectDelay = 1000;
  private maxDelay = 30_000;
  private shouldReconnect = true;
  private url: string;

  constructor(url: string) {
    this.url = url;
  }

  connect() {
    if (this.ws?.readyState === WebSocket.OPEN) return;

    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      console.log("[WS] connected");
      this.reconnectDelay = 1000;
    };

    this.ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data) as WsEvent;
        const handlers = this.listeners.get(msg.type);
        handlers?.forEach((fn) => fn(msg.payload));
      } catch {
        // Ignore malformed messages
      }
    };

    this.ws.onclose = () => {
      console.log("[WS] disconnected");
      if (this.shouldReconnect) {
        setTimeout(() => this.connect(), this.reconnectDelay);
        this.reconnectDelay = Math.min(this.reconnectDelay * 2, this.maxDelay);
      }
    };

    this.ws.onerror = (err) => {
      console.warn("[WS] error", err);
    };
  }

  disconnect() {
    this.shouldReconnect = false;
    this.ws?.close();
    this.ws = null;
  }

  on<T = unknown>(event: WsEventType, fn: Listener<T>) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, new Set());
    }
    this.listeners.get(event)!.add(fn as Listener);
    return () => this.off(event, fn);
  }

  off<T = unknown>(event: WsEventType, fn: Listener<T>) {
    this.listeners.get(event)?.delete(fn as Listener);
  }
}

const backendHost =
  process.env.NEXT_PUBLIC_BACKEND_HOST ||
  (typeof window !== "undefined" ? `${window.location.hostname}:8080` : "localhost:8080");

const WS_URL = process.env.NEXT_PUBLIC_WS_URL || `ws://${backendHost}/ws`;

export const wsClient = new WebSocketClient(WS_URL);
