"use client";

import { Activity, LayoutDashboard, RotateCcw, Settings, Webhook } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Logo } from "@/components/logo";
import { ProjectSwitcher } from "./project-switcher";

const NAV = [
  { href: "/", label: "Overview", icon: LayoutDashboard },
  { href: "/endpoints", label: "Endpoints", icon: Webhook },
  { href: "/events", label: "Event History", icon: Activity },
  { href: "/replays", label: "Replays", icon: RotateCcw },
  { href: "/settings", label: "Settings", icon: Settings },
];

export function Sidebar({ className = "", onNavigate }: { className?: string; onNavigate?: () => void }) {
  const pathname = usePathname();

  return (
    <aside className={`w-60 shrink-0 flex-col border-r border-border bg-surface ${className}`}>
      <div className="flex h-14 items-center px-4">
        <Link href="/" aria-label="WebhookBox home">
          <Logo />
        </Link>
      </div>
      <div className="px-3 pb-3">
        <ProjectSwitcher />
      </div>
      <nav className="flex flex-1 flex-col gap-0.5 px-3" aria-label="Main">
        {NAV.map(({ href, label, icon: Icon }) => {
          const active = href === "/" ? pathname === "/" : pathname === href || pathname.startsWith(`${href}/`);
          return (
            <Link
              key={href}
              href={href}
              onClick={onNavigate}
              aria-current={active ? "page" : undefined}
              className={`flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors ${
                active
                  ? "bg-surface-secondary font-medium text-foreground"
                  : "text-muted hover:bg-surface-secondary hover:text-foreground"
              }`}
            >
              <Icon className={`size-4 ${active ? "text-accent" : ""}`} aria-hidden />
              {label}
            </Link>
          );
        })}
      </nav>
      <div className="px-4 py-4 text-xs text-muted">Self-hosted · Open source</div>
    </aside>
  );
}
