"use client";

import { Dropdown, Label } from "@heroui/react";
import { ChevronsUpDown, LogOut, Settings } from "lucide-react";
import { useRouter } from "next/navigation";
import { useSession } from "@/stores/session";

export function UserMenu() {
  const router = useRouter();
  const user = useSession((s) => s.user);
  const logout = useSession((s) => s.logout);
  if (!user) return null;

  const initials = (user.name || user.email)
    .split(/[\s@.]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((s) => s[0]?.toUpperCase())
    .join("");

  return (
    <Dropdown>
      <Dropdown.Trigger
        aria-label="Account menu"
        className="flex w-full items-center gap-2.5 rounded-md px-2 py-1.5 text-left outline-none transition-colors hover:bg-surface-secondary data-[focus-visible=true]:ring-2 data-[focus-visible=true]:ring-focus"
      >
        <span className="grid size-7 shrink-0 place-items-center rounded-full bg-surface-tertiary font-mono text-[11px] font-medium">
          {initials}
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-[13px] font-medium">{user.name || "Account"}</span>
          <span className="block truncate text-[11px] text-muted">{user.email}</span>
        </span>
        <ChevronsUpDown className="size-3.5 shrink-0 text-muted" aria-hidden />
      </Dropdown.Trigger>
      <Dropdown.Popover placement="top start" className="min-w-[212px]">
        <Dropdown.Menu
          onAction={async (key) => {
            if (key === "settings") router.push("/settings");
            if (key === "logout") {
              await logout().catch(() => undefined);
              router.replace("/login");
            }
          }}
        >
          <Dropdown.Item id="settings" textValue="Settings">
            <Settings className="size-4 text-muted" />
            <Label>Settings</Label>
          </Dropdown.Item>
          <Dropdown.Item id="logout" textValue="Sign out" variant="danger">
            <LogOut className="size-4" />
            <Label>Sign out</Label>
          </Dropdown.Item>
        </Dropdown.Menu>
      </Dropdown.Popover>
    </Dropdown>
  );
}
