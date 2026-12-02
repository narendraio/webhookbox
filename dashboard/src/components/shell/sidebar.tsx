"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Logo } from "@/components/logo";
import { isActive, NAV_GROUPS } from "./nav";
import { ProjectSwitcher } from "./project-switcher";
import { UserMenu } from "./user-menu";

export function Sidebar({ className = "", onNavigate }: { className?: string; onNavigate?: () => void }) {
  const pathname = usePathname();

  return (
    <aside className={`w-[236px] shrink-0 flex-col border-r border-border bg-surface ${className}`}>
      <div className="flex h-14 items-center border-b border-border px-4">
        <Link href="/" aria-label="WebhookBox home" onClick={onNavigate}>
          <Logo />
        </Link>
      </div>

      <div className="px-3 pt-4">
        <p className="mb-1.5 px-2 font-mono text-[10px] uppercase tracking-[0.14em] text-muted">Project</p>
        <ProjectSwitcher />
      </div>

      <nav className="flex flex-1 flex-col gap-6 overflow-y-auto px-3 pt-6" aria-label="Main">
        {NAV_GROUPS.map((group) => (
          <div key={group.label}>
            <p className="mb-1.5 px-2 font-mono text-[10px] uppercase tracking-[0.14em] text-muted">{group.label}</p>
            <ul className="flex flex-col gap-px">
              {group.items.map(({ href, label, icon: Icon }) => {
                const active = isActive(href, pathname);
                return (
                  <li key={href}>
                    <Link
                      href={href}
                      onClick={onNavigate}
                      aria-current={active ? "page" : undefined}
                      className={`group relative flex h-8 items-center gap-2.5 rounded-md px-2 text-[13px] transition-colors ${
                        active
                          ? "bg-surface-secondary font-medium text-foreground"
                          : "text-muted hover:bg-surface-secondary/60 hover:text-foreground"
                      }`}
                    >
                      {active && <span className="absolute -left-3 top-1.5 h-5 w-0.5 rounded-r bg-accent" />}
                      <Icon className={`size-4 ${active ? "text-foreground" : ""}`} strokeWidth={1.75} aria-hidden />
                      {label}
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </nav>

      <div className="border-t border-border p-2">
        <UserMenu />
      </div>
    </aside>
  );
}
