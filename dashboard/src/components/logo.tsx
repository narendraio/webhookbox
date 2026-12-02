export function Logo({ className = "" }: { className?: string }) {
  return (
    <span className={`inline-flex items-center gap-2 font-semibold tracking-tight ${className}`}>
      <span className="grid size-7 place-items-center rounded-md bg-accent text-accent-foreground">
        <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2.2" aria-hidden>
          <path d="M4 7h10M4 12h16M4 17h7" strokeLinecap="round" />
          <circle cx="18" cy="7" r="2" />
        </svg>
      </span>
      WebhookBox
    </span>
  );
}
