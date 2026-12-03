"use client";

import { create } from "zustand";
import type { EventSummary } from "@/lib/types";

type Status = "idle" | "connecting" | "open" | "closed";
type Listener = (msg: LiveMessage) => void;

export interface LiveMessage {
  type: string;
  project_id: string;
  data: unknown;
}

interface LiveState {
  status: Status;
  projectId: string | null;
  /** Newest first, capped. Cleared when switching project. */
  recent: EventSummary[];
  connect: (projectId: string) => void;
  disconnect: () => void;
  subscribe: (fn: Listener) => () => void;
}

const MAX_RECENT = 200;

let socket: WebSocket | null = null;
let retry = 0;
let retryTimer: ReturnType<typeof setTimeout> | null = null;
const listeners = new Set<Listener>();

/**
 * One WebSocket per tab, opened through the dashboard origin (proxied to the API)
 * so the session cookie authenticates it. Reconnects with backoff.
 */
export const useLive = create<LiveState>((set, get) => {
  const open = () => {
    const projectId = get().projectId;
    if (!projectId || typeof window === "undefined") return;
    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const ws = new WebSocket(`${proto}//${window.location.host}/api/v1/ws`);
    socket = ws;
    set({ status: "connecting" });

    ws.onopen = () => {
      retry = 0;
      set({ status: "open" });
      ws.send(JSON.stringify({ type: "subscribe", project_id: projectId }));
    };
    ws.onmessage = (e) => {
      let msg: LiveMessage;
      try {
        msg = JSON.parse(e.data as string);
      } catch {
        return;
      }
      if (msg.project_id !== get().projectId) return;
      if (msg.type === "event.created") {
        set((s) => ({ recent: [msg.data as EventSummary, ...s.recent].slice(0, MAX_RECENT) }));
      }
      listeners.forEach((fn) => fn(msg));
    };
    ws.onclose = () => {
      if (socket !== ws) return; // replaced by a newer connection
      socket = null;
      set({ status: "closed" });
      if (!get().projectId) return;
      const delay = Math.min(30_000, 1000 * 2 ** retry++);
      retryTimer = setTimeout(open, delay);
    };
  };

  return {
    status: "idle",
    projectId: null,
    recent: [],

    connect: (projectId) => {
      if (get().projectId === projectId && socket) return;
      get().disconnect();
      set({ projectId, recent: [] });
      open();
    },

    disconnect: () => {
      if (retryTimer) clearTimeout(retryTimer);
      retryTimer = null;
      const ws = socket;
      socket = null;
      ws?.close();
      set({ status: "idle", projectId: null });
    },

    subscribe: (fn) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
  };
});
