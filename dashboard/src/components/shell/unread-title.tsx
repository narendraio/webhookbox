"use client";

import { useEffect } from "react";
import { useLive } from "@/stores/live";

const PREFIX = /^\(\d+\+?\) /;

/**
 * While the tab is in the background, counts incoming requests and shows them in
 * the tab title, e.g. "(3) Endpoints · WebhookBox". Cleared when the tab is focused.
 */
export function UnreadTitle() {
  const subscribe = useLive((s) => s.subscribe);

  useEffect(() => {
    let unread = 0;
    const render = () => {
      const base = document.title.replace(PREFIX, "");
      document.title = unread > 0 ? `(${unread > 99 ? "99+" : unread}) ${base}` : base;
    };
    const onVisibility = () => {
      if (document.visibilityState === "visible" && unread > 0) {
        unread = 0;
        render();
      }
    };
    const unsubscribe = subscribe((m) => {
      if (m.type !== "event.created" || document.visibilityState === "visible") return;
      unread++;
      render();
    });
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      unsubscribe();
      document.removeEventListener("visibilitychange", onVisibility);
      unread = 0;
      render();
    };
  }, [subscribe]);

  return null;
}
