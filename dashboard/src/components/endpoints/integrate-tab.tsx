"use client";

import { CopyButton } from "@/components/ui";
import type { Endpoint } from "@/lib/types";

function Snippet({ title, description, code }: { title: string; description: string; code: string }) {
  return (
    <section className="overflow-hidden rounded-lg border border-border bg-surface">
      <div className="flex items-start justify-between gap-3 border-b border-border px-5 py-3">
        <div>
          <h3 className="text-sm font-semibold">{title}</h3>
          <p className="mt-0.5 text-[13px] text-muted">{description}</p>
        </div>
        <CopyButton value={code} label={`Copy ${title}`} />
      </div>
      <pre className="overflow-x-auto bg-background px-5 py-4 font-mono text-xs leading-5 text-muted">{code}</pre>
    </section>
  );
}

export function IntegrateTab({ endpoint }: { endpoint: Endpoint }) {
  const url = endpoint.url;
  return (
    <div className="grid gap-5">
      <Snippet
        title="cURL — JSON"
        description="Send a JSON payload."
        code={`curl -X POST "${url}" \\\n  -H "Content-Type: application/json" \\\n  -d '{"event":"order.paid","order_id":"ord_123","amount":4200}'`}
      />
      <Snippet
        title="cURL — form"
        description="Send an urlencoded form, like many legacy providers do."
        code={`curl -X POST "${url}" \\\n  -d "event=order.paid" -d "amount=4200"`}
      />
      <Snippet
        title="Stripe"
        description="Dashboard → Developers → Webhooks → Add endpoint, and paste this URL. Or forward with the Stripe CLI:"
        code={`stripe listen --forward-to "${url}"`}
      />
      <Snippet
        title="GitHub"
        description="Repository → Settings → Webhooks → Add webhook. Payload URL:"
        code={url}
      />
    </div>
  );
}
