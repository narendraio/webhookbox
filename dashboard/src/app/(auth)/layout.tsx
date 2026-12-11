import { AuthShowcase } from "@/components/auth/showcase";
import { Logo } from "@/components/logo";

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <main className="grid min-h-screen lg:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)]">
      <div className="relative isolate flex min-h-screen flex-col px-6 py-7 sm:px-10">
        {/* Soft accent light, visible mostly on small screens where the showcase is hidden. */}
        <div
          aria-hidden
          className="pointer-events-none absolute left-1/2 top-0 -z-10 h-[280px] w-[520px] -translate-x-1/2 rounded-full bg-accent/10 blur-[110px] lg:hidden"
        />

        <header>
          <Logo />
        </header>

        <div className="flex flex-1 items-center justify-center py-12">
          <div className="w-full max-w-[380px]">{children}</div>
        </div>

        <footer className="flex flex-wrap items-center gap-3 font-mono text-[11px] text-muted">
          <span>Self-hosted</span>
          <span className="size-1 rounded-full bg-border" />
          <span>MIT licensed</span>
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
      </div>

      <AuthShowcase />
    </main>
  );
}
