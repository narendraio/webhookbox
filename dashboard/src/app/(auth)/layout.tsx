import { Logo } from "@/components/logo";

const FEATURES = [
  ["Capture", "Unique URLs that record every method, header and body."],
  ["Inspect", "Live request stream with JSON, XML, form and binary viewers."],
  ["Replay", "Re-send any event to any URL with retries and edits."],
];

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <main className="grid min-h-screen lg:grid-cols-[1.1fr_1fr]">
      <section className="dot-grid relative hidden flex-col justify-between border-r border-border bg-surface p-10 lg:flex">
        <Logo />
        <div className="max-w-lg">
          <p className="font-mono text-xs uppercase tracking-[0.18em] text-accent">Webhook debugging, self-hosted</p>
          <h1 className="mt-4 text-4xl font-semibold leading-[1.1] tracking-tight">
            Catch every webhook.
            <br />
            <span className="text-muted">See exactly what was sent.</span>
          </h1>
          <div className="mt-8 overflow-hidden rounded-lg border border-border bg-background font-mono text-[13px]">
            <div className="flex items-center gap-1.5 border-b border-border px-3 py-2">
              <span className="size-2.5 rounded-full bg-surface-tertiary" />
              <span className="size-2.5 rounded-full bg-surface-tertiary" />
              <span className="size-2.5 rounded-full bg-surface-tertiary" />
              <span className="ml-2 text-xs text-muted">example</span>
            </div>
            <pre className="overflow-x-auto px-4 py-3 leading-6">
              <span className="text-muted">$ </span>curl -X POST <span className="text-accent">$WEBHOOK_URL</span> \{"\n"}
              {"    "}-H <span className="text-success">&apos;Content-Type: application/json&apos;</span> \{"\n"}
              {"    "}-d <span className="text-success">&apos;{"{"}&quot;event&quot;:&quot;order.paid&quot;{"}"}&apos;</span>
            </pre>
          </div>
          <dl className="mt-10 grid gap-5">
            {FEATURES.map(([title, body]) => (
              <div key={title} className="grid grid-cols-[88px_1fr] gap-4 text-sm">
                <dt className="font-mono text-xs uppercase tracking-wider text-muted">{title}</dt>
                <dd>{body}</dd>
              </div>
            ))}
          </dl>
        </div>
        <p className="font-mono text-xs text-muted">Open source · MIT</p>
      </section>
      <section className="flex flex-col items-center justify-center px-6 py-12">
        <Logo className="mb-10 lg:hidden" />
        <div className="w-full max-w-sm">{children}</div>
      </section>
    </main>
  );
}
