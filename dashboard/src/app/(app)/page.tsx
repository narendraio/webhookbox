"use client";

import { ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { LiveDot, MethodBadge, StatusBadge } from "@/components/badges";
import { ActivityChart } from "@/components/overview/activity-chart";
import { PageHeader } from "@/components/ui";
import { api } from "@/lib/api";
import { timeAgo } from "@/lib/format";
import type { EventSummary, Paginated, ProjectStats } from "@/lib/types";
import { useLive } from "@/stores/live";
import { useCurrentProject, useSession } from "@/stores/session";

const STEPS = [
  { title: "Create an endpoint", body: "Get a unique URL that records every request.", href: "/endpoints" },
  { title: "Send a webhook", body: "Point any provider at it, or click “Send test request”.", href: "/endpoints" },
  { title: "Inspect and search", body: "Browse every request with filters in Event History.", href: "/events" },
];

export default function OverviewPage() {
  const user = useSession((s) => s.user);
  const project = useCurrentProject();
  const liveStatus = useLive((s) => s.status);
  const subscribe = useLive((s) => s.subscribe);
  const [stats, setStats] = useState<ProjectStats | null>(null);
  const [recent, setRecent] = useState<EventSummary[]>([]);

  const load = useCallback(() => {
    if (!project) return;
    api<ProjectStats>(`/projects/${project.id}/stats`).then(setStats, () => undefined);
    api<Paginated<EventSummary>>(`/projects/${project.id}/events?per_page=8`).then((r) => setRecent(r.data), () => undefined);
  }, [project]);

  useEffect(load, [load]);
  useEffect(
    () =>
      subscribe((m) => {
        if (m.type !== "event.created") return;
        const ev = m.data as EventSummary;
        setRecent((r) => [ev, ...r.filter((e) => e.id !== ev.id)].slice(0, 8));
        setStats((s) =>
          s && {
            ...s,
            events_24h: s.events_24h + 1,
            events_total: s.events_total + 1,
            success_24h: s.success_24h + (ev.response_status >= 200 && ev.response_status < 300 ? 1 : 0),
            hourly: [...s.hourly.slice(0, -1), (s.hourly.at(-1) ?? 0) + 1],
          },
        );
      }),
    [subscribe],
  );

  const successRate = stats && stats.events_24h > 0 ? Math.round((stats.success_24h / stats.events_24h) * 100) : null;
  const isNew = stats !== null && stats.endpoints === 0;

  return (
    <>
      <PageHeader
        eyebrow="Overview"
        title={`Good to see you${user?.name ? `, ${user.name.split(" ")[0]}` : ""}`}
        description={project ? `Activity in ${project.name}.` : undefined}
        actions={<LiveDot status={liveStatus} />}
      />

      <div className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-border bg-border lg:grid-cols-4">
        <Stat label="Endpoints" value={stats?.endpoints} sub={stats ? `${stats.enabled_endpoints} enabled` : undefined} />
        <Stat label="Requests · 24h" value={stats?.events_24h} />
        <Stat label="2xx responses · 24h" value={successRate === null ? (stats ? "—" : undefined) : `${successRate}%`} />
        <Stat label="Requests · all time" value={stats?.events_total} />
      </div>

      <div className="mt-6 grid gap-6 lg:grid-cols-[1fr_380px]">
        <section className="rounded-lg border border-border bg-surface p-5">
          <h2 className="mb-5 text-sm font-semibold">Requests per hour · last 24 hours</h2>
          {stats ? <ActivityChart hourly={stats.hourly} /> : <div className="h-32" />}
        </section>

        <section className="overflow-hidden rounded-lg border border-border bg-surface">
          <div className="flex items-center justify-between border-b border-border px-5 py-3">
            <h2 className="text-sm font-semibold">Recent activity</h2>
            <Link href="/events" className="inline-flex items-center gap-1 text-xs text-muted hover:text-foreground">
              All events <ArrowUpRight className="size-3.5" />
            </Link>
          </div>
          {recent.length === 0 ? (
            <p className="px-5 py-10 text-center text-sm text-muted">No requests yet.</p>
          ) : (
            <ul className="divide-y divide-border">
              {recent.map((e) => (
                <li key={e.id}>
                  <Link
                    href={`/endpoints/${e.endpoint_id}`}
                    className="grid grid-cols-[52px_1fr_auto] items-center gap-2 px-5 py-2.5 transition-colors hover:bg-surface-secondary/50"
                  >
                    <MethodBadge method={e.method} />
                    <span className="min-w-0">
                      <span className="block truncate text-[13px]">{e.endpoint_name}</span>
                      <span className="block truncate font-mono text-[11px] text-muted">
                        {e.path} · {timeAgo(e.received_at)}
                      </span>
                    </span>
                    <StatusBadge status={e.response_status} />
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      {isNew && (
        <section className="mt-6 rounded-lg border border-border bg-surface">
          <h2 className="border-b border-border px-5 py-3 text-sm font-semibold">Getting started</h2>
          <ol className="grid divide-y divide-border md:grid-cols-3 md:divide-x md:divide-y-0">
            {STEPS.map((s, i) => (
              <li key={s.title}>
                <Link href={s.href} className="block px-5 py-4 transition-colors hover:bg-surface-secondary/50">
                  <span className="font-mono text-xs text-accent">{String(i + 1).padStart(2, "0")}</span>
                  <span className="mt-1 block text-sm font-medium">{s.title}</span>
                  <span className="mt-0.5 block text-[13px] text-muted">{s.body}</span>
                </Link>
              </li>
            ))}
          </ol>
        </section>
      )}
    </>
  );
}

function Stat({ label, value, sub }: { label: string; value?: number | string; sub?: string }) {
  return (
    <div className="bg-surface px-5 py-4">
      <p className="font-mono text-[10px] uppercase tracking-wider text-muted">{label}</p>
      <p className="mt-2 text-2xl font-semibold tabular-nums tracking-tight">
        {value === undefined ? <span className="text-muted">·</span> : typeof value === "number" ? value.toLocaleString() : value}
      </p>
      {sub && <p className="mt-0.5 text-xs text-muted">{sub}</p>}
    </div>
  );
}
