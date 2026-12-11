import { CheckCircle2, RotateCcw, ShieldCheck, Zap } from "lucide-react";
import { MethodBadge, StatusBadge } from "@/components/badges";

const STREAM = [
  { source: "stripe", method: "POST", path: "/invoice.paid", status: 200, ms: 12 },
  { source: "github", method: "POST", path: "/push", status: 200, ms: 8 },
  { source: "shopify", method: "POST", path: "/orders/create", status: 201, ms: 15 },
  { source: "stripe", method: "POST", path: "/charge.failed", status: 400, ms: 9 },
  { source: "slack", method: "POST", path: "/events", status: 200, ms: 6 },
  { source: "github", method: "POST", path: "/pull_request", status: 200, ms: 11 },
  { source: "twilio", method: "POST", path: "/sms/inbound", status: 204, ms: 7 },
  { source: "custom", method: "PUT", path: "/sync/users", status: 500, ms: 31 },
];

const POINTS = [
  { icon: Zap, text: "Live capture with every header, query and byte of the body" },
  { icon: RotateCcw, text: "Replay any request to localhost or staging" },
  { icon: ShieldCheck, text: "Signature checks, response rules and alerts" },
];

/** Decorative right-hand panel on the sign-in pages: a looping stream of requests. */
export function AuthShowcase() {
  return (
    <aside className="relative hidden overflow-hidden p-3 lg:block">
      <div className="relative flex h-full flex-col overflow-hidden rounded-2xl border border-border bg-surface">
        <div
          aria-hidden
          className="auth-grid pointer-events-none absolute inset-0 [mask-image:radial-gradient(ellipse_80%_70%_at_70%_40%,black_10%,transparent_75%)]"
        />
        <div
          aria-hidden
          className="pointer-events-none absolute -right-24 -top-24 size-[420px] rounded-full bg-accent/15 blur-[120px]"
        />

        <div className="relative px-12 pt-14">
          <p className="inline-flex items-center gap-2 rounded-full border border-border bg-background/60 px-3 py-1 font-mono text-[11px] text-muted backdrop-blur">
            <span className="relative flex size-1.5">
              <span className="absolute inline-flex size-full rounded-full bg-success opacity-70 motion-safe:animate-ping" />
              <span className="relative inline-flex size-1.5 rounded-full bg-success" />
            </span>
            Listening for webhooks
          </p>
          <h2 className="mt-6 max-w-md text-[34px] font-semibold leading-[1.1] tracking-tight">
            Catch every webhook.
            <br />
            <span className="text-muted">Debug it in seconds.</span>
          </h2>
          <ul className="mt-8 flex max-w-md flex-col gap-3">
            {POINTS.map(({ icon: Icon, text }) => (
              <li key={text} className="flex items-start gap-3 text-sm text-muted">
                <Icon className="mt-0.5 size-4 shrink-0 text-accent" strokeWidth={1.75} />
                {text}
              </li>
            ))}
          </ul>
        </div>

        {/* Request stream: the list is rendered twice and scrolled by half its height for a seamless loop. */}
        <div
          aria-hidden
          className="relative mx-12 mb-12 mt-10 min-h-0 flex-1 overflow-hidden rounded-xl border border-border bg-background/70 backdrop-blur [mask-image:linear-gradient(to_bottom,transparent,black_18%,black_82%,transparent)]"
        >
          <div className="auth-stream flex flex-col">
            {[...STREAM, ...STREAM].map((r, i) => (
              <div
                key={i}
                className="grid grid-cols-[64px_56px_1fr_auto_44px] items-center gap-3 border-b border-border px-5 py-3"
              >
                <span className="font-mono text-[11px] text-muted">{r.source}</span>
                <MethodBadge method={r.method} />
                <code className="truncate text-xs">{r.path}</code>
                <StatusBadge status={r.status} />
                <span className="text-right font-mono text-[11px] text-muted">{r.ms}ms</span>
              </div>
            ))}
          </div>
        </div>

        <p className="relative flex items-center gap-2 px-12 pb-8 text-xs text-muted">
          <CheckCircle2 className="size-3.5 text-success" />
          Stored before it&apos;s acknowledged. Nothing gets dropped.
        </p>
      </div>
    </aside>
  );
}
