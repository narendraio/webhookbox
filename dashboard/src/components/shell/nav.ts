import { Activity, BellRing, LayoutGrid, RotateCcw, Settings, Webhook, type LucideIcon } from "lucide-react";

export interface NavItem {
  href: string;
  label: string;
  icon: LucideIcon;
}

export const NAV_GROUPS: { label: string; items: NavItem[] }[] = [
  {
    label: "Workspace",
    items: [
      { href: "/", label: "Overview", icon: LayoutGrid },
      { href: "/endpoints", label: "Endpoints", icon: Webhook },
      { href: "/events", label: "Event History", icon: Activity },
      { href: "/replays", label: "Replays", icon: RotateCcw },
      { href: "/alerts", label: "Alerts", icon: BellRing },
    ],
  },
  {
    label: "Configure",
    items: [{ href: "/settings", label: "Settings", icon: Settings }],
  },
];

export function isActive(href: string, pathname: string): boolean {
  return href === "/" ? pathname === "/" : pathname === href || pathname.startsWith(`${href}/`);
}

export function currentNavItem(pathname: string): NavItem | undefined {
  return NAV_GROUPS.flatMap((g) => g.items).find((i) => isActive(i.href, pathname));
}
