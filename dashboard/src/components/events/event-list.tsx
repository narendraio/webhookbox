"use client";

import { useEffect } from "react";
import { MethodBadge, StatusBadge } from "@/components/badges";
import { formatBytes, formatTime } from "@/lib/format";
import type { EventSummary } from "@/lib/types";

export function EventList({
  events,
  selectedId,
  onSelect,
  showEndpoint = false,
  freshIds,
}: {
  events: EventSummary[];
  selectedId: string | null;
  onSelect: (id: string) => void;
  showEndpoint?: boolean;
  freshIds?: Set<string>;
}) {
  // j / ↓ selects the next (older) request, k / ↑ the previous one.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || e.defaultPrevented) return;
      const t = e.target as HTMLElement | null;
      if (t && (t.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(t.tagName))) return;
      if (document.querySelector('[role="dialog"]')) return;
      const step = e.key === "j" || e.key === "ArrowDown" ? 1 : e.key === "k" || e.key === "ArrowUp" ? -1 : 0;
      if (step === 0 || events.length === 0) return;
      e.preventDefault();
      const i = events.findIndex((x) => x.id === selectedId);
      const next = events[Math.min(events.length - 1, Math.max(0, i === -1 ? 0 : i + step))];
      onSelect(next.id);
      document.getElementById(`event-row-${next.id}`)?.scrollIntoView({ block: "nearest" });
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [events, selectedId, onSelect]);

  return (
    <ul className="divide-y divide-border" role="listbox" aria-label="Captured requests">
      {events.map((e) => {
        const selected = e.id === selectedId;
        return (
          <li key={e.id} id={`event-row-${e.id}`} role="option" aria-selected={selected}>
            <button
              type="button"
              onClick={() => onSelect(e.id)}
              className={`relative grid w-full grid-cols-[56px_1fr_auto] items-center gap-2 px-4 py-2.5 text-left transition-colors ${
                selected ? "bg-surface-secondary" : "hover:bg-surface-secondary/50"
              } ${freshIds?.has(e.id) ? "animate-[flash_1.2s_ease-out]" : ""}`}
            >
              {selected && <span className="absolute inset-y-0 left-0 w-0.5 bg-accent" />}
              <MethodBadge method={e.method} />
              <span className="min-w-0">
                <span className="block truncate font-mono text-xs">{e.path}</span>
                <span className="block truncate text-[11px] text-muted">
                  {showEndpoint ? `${e.endpoint_name} · ` : ""}
                  {formatTime(e.received_at)} · {formatBytes(e.body_size)}
                  {e.matched_rule_name && <span className="text-accent"> · {e.matched_rule_name}</span>}
                  {e.schema_valid === false && <span className="text-danger"> · schema ✗</span>}
                </span>
              </span>
              <StatusBadge status={e.response_status} />
            </button>
          </li>
        );
      })}
    </ul>
  );
}

/** Small hint shown next to request counts. */
export function KeyboardHint() {
  return (
    <span className="hidden items-center gap-1 font-mono text-[10px] text-muted lg:inline-flex" title="Keyboard navigation">
      <kbd className="rounded border border-border px-1">j</kbd>
      <kbd className="rounded border border-border px-1">k</kbd>
      navigate
    </span>
  );
}
