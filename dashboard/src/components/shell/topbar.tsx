"use client";

import { Button, SearchField } from "@heroui/react";
import { BookOpen, Menu, Moon, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { useCurrentProject } from "@/stores/session";
import { currentNavItem } from "./nav";
import { Shortcuts } from "./shortcuts";

export function Topbar({ onOpenNav }: { onOpenNav: () => void }) {
  const router = useRouter();
  const pathname = usePathname();
  const project = useCurrentProject();
  const page = currentNavItem(pathname);
  const [query, setQuery] = useState("");
  const searchRef = useRef<HTMLInputElement>(null);

  // ⌘K / Ctrl+K focuses search.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        searchRef.current?.focus();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b border-border bg-background/85 px-4 backdrop-blur-md md:px-6">
      <Button isIconOnly variant="ghost" size="sm" className="md:hidden" aria-label="Open navigation" onPress={onOpenNav}>
        <Menu className="size-4" />
      </Button>

      <nav aria-label="Breadcrumb" className="hidden min-w-0 items-center gap-2 text-[13px] sm:flex">
        <span className="truncate text-muted">{project?.name}</span>
        <span className="text-border">/</span>
        <span className="truncate font-medium">{page?.label}</span>
      </nav>

      <div className="ml-auto flex items-center gap-2">
        <SearchField
          aria-label="Search events"
          className="w-56 lg:w-72"
          value={query}
          onChange={setQuery}
          onSubmit={(value) => {
            const q = value.trim();
            router.push(q ? `/events?q=${encodeURIComponent(q)}` : "/events");
          }}
        >
          <SearchField.Group>
            <SearchField.SearchIcon />
            <SearchField.Input ref={searchRef} placeholder="Search events…" />
            {query ? (
              <SearchField.ClearButton />
            ) : (
              <kbd className="mr-2 hidden rounded border border-border px-1.5 py-px text-[10px] text-muted sm:block">⌘K</kbd>
            )}
          </SearchField.Group>
        </SearchField>
        <div className="mx-1 hidden h-5 w-px bg-border sm:block" />
        <a
          href="https://github.com/narendraio/webhookbox#readme"
          target="_blank"
          rel="noreferrer"
          className="hidden size-8 place-items-center rounded-md text-muted transition-colors hover:bg-surface-secondary hover:text-foreground sm:grid"
          aria-label="Documentation"
          title="Documentation"
        >
          <BookOpen className="size-4" strokeWidth={1.75} />
        </a>
        <Shortcuts />
        <ThemeToggle />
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
      {isDark ? <Sun className="size-4" strokeWidth={1.75} /> : <Moon className="size-4" strokeWidth={1.75} />}
    </Button>
  );
}
