export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <main className="relative isolate flex min-h-screen flex-col items-center justify-center overflow-hidden px-5 py-16">
      {/* Fine grid that fades out from the centre. */}
      <div
        aria-hidden
        className="auth-grid pointer-events-none absolute inset-0 -z-10 [mask-image:radial-gradient(ellipse_60%_55%_at_50%_45%,black_20%,transparent_75%)]"
      />
      {/* Soft accent light behind the card. */}
      <div
        aria-hidden
        className="pointer-events-none absolute left-1/2 top-[18%] -z-10 h-[340px] w-[620px] -translate-x-1/2 rounded-full bg-accent/15 blur-[120px]"
      />

      <div className="w-full max-w-[400px]">{children}</div>

      <footer className="mt-10 flex items-center gap-3 font-mono text-[11px] text-muted">
        <span>Self-hosted</span>
        <span className="size-1 rounded-full bg-border" />
        <span>Open source</span>
        <span className="size-1 rounded-full bg-border" />
        <a
          href="https://github.com/narendraio/webhookbox"
          target="_blank"
          rel="noreferrer"
          className="transition-colors hover:text-foreground"
        >
          GitHub
        </a>
      </footer>
    </main>
  );
}
