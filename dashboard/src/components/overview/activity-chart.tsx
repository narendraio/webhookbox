"use client";

import { useState } from "react";

/** Requests per hour for the last 24 hours (oldest first). Single series, so no legend. */
export function ActivityChart({ hourly }: { hourly: number[] }) {
  const [hover, setHover] = useState<number | null>(null);
  const max = Math.max(1, ...hourly);
  const now = new Date();
  now.setMinutes(0, 0, 0);
  const hourAt = (i: number) => new Date(now.getTime() - (hourly.length - 1 - i) * 3600e3);
  const label = (d: Date) => d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });

  return (
    <figure>
      <div className="relative flex h-28 items-end gap-0.5" role="img" aria-label="Requests per hour, last 24 hours">
        {hourly.map((n, i) => (
          <div
            key={i}
            className="group relative flex h-full flex-1 items-end"
            onMouseEnter={() => setHover(i)}
            onMouseLeave={() => setHover(null)}
          >
            <div
              className={`w-full rounded-t-[3px] transition-colors ${hover === i ? "bg-accent" : "bg-accent/55"}`}
              style={{ height: n === 0 ? "2px" : `${Math.max(4, (n / max) * 100)}%`, opacity: n === 0 ? 0.35 : 1 }}
            />
            {hover === i && (
              <div className="pointer-events-none absolute bottom-full left-1/2 z-10 mb-2 -translate-x-1/2 whitespace-nowrap rounded-md border border-border bg-overlay px-2 py-1 text-[11px] shadow-lg">
                <span className="font-medium">{n.toLocaleString()}</span>
                <span className="text-muted"> requests · {label(hourAt(i))}</span>
              </div>
            )}
          </div>
        ))}
      </div>
      <figcaption className="mt-2 flex justify-between font-mono text-[10px] text-muted">
        <span>{label(hourAt(0))}</span>
        <span>now</span>
      </figcaption>
      <table className="sr-only">
        <caption>Requests per hour</caption>
        <tbody>
          {hourly.map((n, i) => (
            <tr key={i}>
              <th>{label(hourAt(i))}</th>
              <td>{n}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </figure>
  );
}
