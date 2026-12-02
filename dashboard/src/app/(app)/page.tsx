"use client";

import { ArrowUpRight } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { CopyButton, PageHeader, formatDate } from "@/components/ui";
import { api } from "@/lib/api";
import type { ApiKey, ListResponse, ProjectSettings } from "@/lib/types";
import { useCurrentProject, useSession } from "@/stores/session";

const STEPS = [
  {
    title: "Create an endpoint",
    body: "Get a unique, unguessable URL that records every request sent to it.",
    href: "/endpoints",
    cta: "Open endpoints",
  },
  {
    title: "Send a webhook",
    body: "Point Stripe, GitHub or any service at the URL — or fire one with cURL.",
    href: "/endpoints",
    cta: "See an example",
  },
  {
    title: "Inspect and replay",
    body: "Watch requests arrive live, then replay them to your local or staging server.",
    href: "/events",
    cta: "Event history",
  },
  {
    title: "Automate with an API key",
    body: "Manage endpoints and events from scripts and CI with a project-scoped key.",
    href: "/settings",
    cta: "Create a key",
  },
];

const CURL = `curl -X POST "$WEBHOOK_URL" \\
  -H "Content-Type: application/json" \\
  -d '{"event":"order.paid","amount":4200}'`;

export default function OverviewPage() {
  const user = useSession((s) => s.user);
  const project = useCurrentProject();
  const [settings, setSettings] = useState<ProjectSettings | null>(null);
  const [keys, setKeys] = useState<ApiKey[] | null>(null);

  useEffect(() => {
    if (!project) return;
    api<ProjectSettings>(`/projects/${project.id}/settings`).then(setSettings, () => undefined);
    api<ListResponse<ApiKey>>(`/projects/${project.id}/api-keys`).then((r) => setKeys(r.data), () => undefined);
  }, [project]);

  const activeKeys = keys?.filter((k) => !k.revoked_at && (!k.expires_at || new Date(k.expires_at) > new Date()));

  return (
    <>
      <PageHeader
        eyebrow="Overview"
        title={`Good to see you${user?.name ? `, ${user.name.split(" ")[0]}` : ""}`}
        description="Set up your first endpoint and start capturing webhooks."
      />

      <div className="grid gap-6 lg:grid-cols-[1fr_340px]">
        <section aria-labelledby="getting-started" className="self-start rounded-lg border border-border bg-surface">
          <div className="flex items-center justify-between border-b border-border px-5 py-3.5">
            <h2 id="getting-started" className="text-sm font-semibold">
              Getting started
            </h2>
            <span className="font-mono text-[11px] text-muted">{STEPS.length} steps</span>
          </div>
          <ol>
            {STEPS.map((step, i) => (
              <li key={step.title} className="group border-b border-border last:border-b-0">
                <Link
                  href={step.href}
                  className="grid grid-cols-[40px_1fr_auto] items-start gap-3 px-5 py-4 transition-colors hover:bg-surface-secondary/50"
                >
                  <span className="mt-0.5 grid size-7 place-items-center rounded-md border border-border font-mono text-xs text-muted group-hover:border-accent group-hover:text-accent">
                    {String(i + 1).padStart(2, "0")}
                  </span>
                  <span>
                    <span className="block text-sm font-medium">{step.title}</span>
                    <span className="mt-0.5 block text-[13px] text-muted">{step.body}</span>
                  </span>
                  <span className="mt-1 hidden items-center gap-1 text-xs text-muted group-hover:text-foreground sm:flex">
                    {step.cta}
                    <ArrowUpRight className="size-3.5" />
                  </span>
                </Link>
              </li>
            ))}
          </ol>
        </section>

        <div className="flex flex-col gap-6">
          <section aria-labelledby="project-facts" className="rounded-lg border border-border bg-surface">
            <h2 id="project-facts" className="border-b border-border px-5 py-3.5 text-sm font-semibold">
              Project
            </h2>
            <dl className="divide-y divide-border text-[13px]">
              <Fact label="Name" value={project?.name ?? "—"} />
              <Fact label="Created" value={formatDate(project?.created_at)} />
              <Fact label="Retention" value={settings ? `${settings.retention_days} days` : "—"} />
              <Fact label="Active API keys" value={activeKeys ? String(activeKeys.length) : "—"} />
              <div className="flex items-center justify-between gap-3 px-5 py-2.5">
                <dt className="text-muted">ID</dt>
                <dd className="flex min-w-0 items-center gap-1">
                  <code className="truncate text-xs">{project?.id}</code>
                  {project && <CopyButton value={project.id} label="Copy project ID" />}
                </dd>
              </div>
            </dl>
          </section>

          <section aria-labelledby="curl-example" className="overflow-hidden rounded-lg border border-border bg-surface">
            <div className="flex items-center justify-between border-b border-border py-1.5 pl-5 pr-2">
              <h2 id="curl-example" className="text-sm font-semibold">
                Send a test request
              </h2>
              <CopyButton value={CURL} label="Copy command" />
            </div>
            <pre className="overflow-x-auto bg-background px-5 py-4 font-mono text-xs leading-5 text-muted">
              {CURL}
            </pre>
          </section>
        </div>
      </div>
    </>
  );
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-3 px-5 py-2.5">
      <dt className="text-muted">{label}</dt>
      <dd className="truncate font-medium">{value}</dd>
    </div>
  );
}
