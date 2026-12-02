"use client";

import { Avatar, Button, Dropdown, Label, SearchField } from "@heroui/react";
import { LogOut, Menu, Moon, Settings, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { useRouter } from "next/navigation";
import { useState, useSyncExternalStore } from "react";
import { useSession } from "@/stores/session";

export function Topbar({ onOpenNav }: { onOpenNav: () => void }) {
  const router = useRouter();
  const [query, setQuery] = useState("");

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b border-border bg-background/90 px-4 backdrop-blur md:px-8">
      <Button isIconOnly variant="ghost" size="sm" className="md:hidden" aria-label="Open navigation" onPress={onOpenNav}>
        <Menu className="size-5" />
      </Button>
      <SearchField
        aria-label="Search events"
        className="max-w-md flex-1"
        value={query}
        onChange={setQuery}
        onSubmit={(value) => {
          const q = value.trim();
          router.push(q ? `/events?q=${encodeURIComponent(q)}` : "/events");
        }}
      >
        <SearchField.Group>
          <SearchField.SearchIcon />
          <SearchField.Input placeholder="Search events by path, header or body…" />
          <SearchField.ClearButton />
        </SearchField.Group>
      </SearchField>
      <div className="ml-auto flex items-center gap-1">
        <ThemeToggle />
        <UserMenu />
      </div>
    </header>
  );
}

function ThemeToggle() {
  const { resolvedTheme, setTheme } = useTheme();
  // The theme is only known on the client; render the dark default during SSR.
  const mounted = useSyncExternalStore(
    () => () => {},
    () => true,
    () => false,
  );

  const isDark = !mounted || resolvedTheme === "dark";
  return (
    <Button
      isIconOnly
      variant="ghost"
      size="sm"
      aria-label={isDark ? "Switch to light theme" : "Switch to dark theme"}
      onPress={() => setTheme(isDark ? "light" : "dark")}
    >
      {isDark ? <Sun className="size-4" /> : <Moon className="size-4" />}
    </Button>
  );
}

function UserMenu() {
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
      <Button isIconOnly variant="ghost" size="sm" aria-label="Account menu" className="rounded-full">
        <Avatar size="sm">
          <Avatar.Fallback>{initials}</Avatar.Fallback>
        </Avatar>
      </Button>
      <Dropdown.Popover placement="bottom end" className="min-w-56">
        <div className="border-b border-border px-3 py-2">
          <p className="truncate text-sm font-medium">{user.name || "Account"}</p>
          <p className="truncate text-xs text-muted">{user.email}</p>
        </div>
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
