export function Logo({ className = "" }: { className?: string }) {
  return (
    <span className={`inline-flex items-center gap-2.5 text-[15px] font-semibold tracking-tight ${className}`}>
      <span className="relative grid size-6 place-items-center rounded-[5px] bg-foreground text-background">
        <svg viewBox="0 0 16 16" className="size-3.5" fill="none" aria-hidden>
          <path d="M2.5 4.5h7M2.5 8h11M2.5 11.5h5" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
        </svg>
        <span className="absolute -right-0.5 -top-0.5 size-2 rounded-full bg-accent ring-2 ring-background" />
      </span>
      WebhookBox
    </span>
  );
}
