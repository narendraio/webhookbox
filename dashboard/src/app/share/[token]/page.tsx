"use client";

import { Button, Spinner, Tabs } from "@heroui/react";
import { Check, Clock, Link2, ShieldCheck } from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { MethodBadge, StatusBadge } from "@/components/badges";
import { BodyViewer, KeyValueTable } from "@/components/events/body-viewer";
import { Logo } from "@/components/logo";
import { formatDate } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import { formatBytes, formatDuration } from "@/lib/format";
import type { EventDetail } from "@/lib/types";

interface SharedResponse {
  event: EventDetail;
  project_name: string;
  expires_at: string;
  redacted_headers: string[];
}

/** Public, read-only view of one shared request. No session required. */
export default function SharedEventPage() {
  const { token } = useParams<{ token: string }>();
  const [data, setData] = useState<SharedResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api<SharedResponse>(`/shared/${encodeURIComponent(token)}`).then(setData, (err) => setError(errorMessage(err)));
  }, [token]);

  return (
    <main className="mx-auto min-h-screen max-w-4xl px-5 py-10">
      <header className="mb-8 flex items-center justify-between">
        <Link href="/">
          <Logo />
        </Link>
        <div className="flex items-center gap-3">
          <span className="hidden font-mono text-[11px] text-muted sm:inline">Shared request · read-only</span>
          {data && <CopyLinkButton />}
        </div>
      </header>

      {error && (
        <div className="rounded-lg border border-border bg-surface px-6 py-16 text-center">
          <p className="font-medium">This link is invalid or has expired</p>
          <p className="mt-1 text-sm text-muted">{error}</p>
        </div>
      )}
      {!error && !data && (
        <div className="grid place-items-center py-24">
          <Spinner aria-label="Loading shared request" />
        </div>
      )}
      {data && <SharedEvent data={data} />}
    </main>
  );
}

function SharedEvent({ data }: { data: SharedResponse }) {
  const e = data.event;
  const headerRows = Object.entries(e.headers)
    .sort(([a], [b]) => a.localeCompare(b))
    .flatMap(([k, vs]) => vs.map((v) => [k, v] as [string, string]));
  const queryRows = Object.entries(e.query).flatMap(([k, vs]) => vs.map((v) => [k, v] as [string, string]));

  return (
    <article className="overflow-hidden rounded-lg border border-border bg-surface">
      <div className="border-b border-border px-6 py-5">
        <p className="text-xs text-muted">
          {data.project_name} · {e.endpoint_name}
        </p>
        <div className="mt-2 flex items-center gap-2">
          <MethodBadge method={e.method} className="w-auto" />
          <code className="truncate text-base">{e.path}</code>
          <StatusBadge status={e.response_status} />
        </div>
        <p className="mt-2 font-mono text-[11px] text-muted">
          {new Date(e.received_at).toLocaleString()} · {formatBytes(e.body_size)} · {formatDuration(e.duration_us)}
        </p>
        <p className="mt-1 flex items-center gap-1.5 text-xs text-muted" title={formatDate(data.expires_at)}>
          <Clock className="size-3.5" /> {expiresIn(data.expires_at)}
        </p>
        {data.redacted_headers.length > 0 && (
          <p className="mt-3 flex items-center gap-1.5 text-xs text-muted">
            <ShieldCheck className="size-3.5 text-success" /> Hidden by the sharer: {data.redacted_headers.join(", ")}
          </p>
        )}
      </div>
      <Tabs variant="secondary" className="px-6 pt-2">
        <Tabs.ListContainer>
          <Tabs.List aria-label="Request details">
            <Tabs.Tab id="body">
              Body
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="headers">
              Headers
              <Tabs.Indicator />
            </Tabs.Tab>
            <Tabs.Tab id="query">
              Query
              <Tabs.Indicator />
            </Tabs.Tab>
          </Tabs.List>
        </Tabs.ListContainer>
        <Tabs.Panel id="body" className="py-5">
          <BodyViewer contentType={e.content_type} text={e.body_text} base64={e.body_base64} size={e.body_size} filename={`event-${e.id}`} />
        </Tabs.Panel>
        <Tabs.Panel id="headers" className="py-5">
          <KeyValueTable rows={headerRows} empty="No headers" />
        </Tabs.Panel>
        <Tabs.Panel id="query" className="py-5">
          <KeyValueTable rows={queryRows} empty="No query parameters" />
        </Tabs.Panel>
      </Tabs>
    </article>
  );
}

function CopyLinkButton() {
  const [copied, setCopied] = useState(false);
  return (
    <Button
      size="sm"
      variant="secondary"
      onPress={async () => {
        await navigator.clipboard.writeText(window.location.href);
        setCopied(true);
        setTimeout(() => setCopied(false), 1500);
      }}
    >
      {copied ? <Check className="size-3.5 text-success" /> : <Link2 className="size-3.5" />}
      {copied ? "Copied" : "Copy link"}
    </Button>
  );
}

/** "Link expires in 3 days" style label for the share expiry. */
function expiresIn(iso: string): string {
  const ms = new Date(iso).getTime() - Date.now();
  if (ms <= 0) return "Link has expired";
  const mins = Math.round(ms / 60_000);
  if (mins < 60) return `Link expires in ${mins} minute${mins === 1 ? "" : "s"}`;
  const hours = Math.round(mins / 60);
  if (hours < 48) return `Link expires in ${hours} hour${hours === 1 ? "" : "s"}`;
  const days = Math.round(hours / 24);
  return `Link expires in ${days} days`;
}
