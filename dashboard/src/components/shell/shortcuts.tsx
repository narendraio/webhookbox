"use client";

import { Button, Modal } from "@heroui/react";
import { Keyboard } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

const GOTO: Record<string, { href: string; label: string }> = {
  o: { href: "/", label: "Overview" },
  n: { href: "/endpoints", label: "Endpoints" },
  e: { href: "/events", label: "Event History" },
  a: { href: "/alerts", label: "Alerts" },
  s: { href: "/settings", label: "Settings" },
};

const GENERAL: [string[], string][] = [
  [["⌘", "K"], "Search events"],
  [["j"], "Next request in a list"],
  [["k"], "Previous request in a list"],
  [["?"], "Show this help"],
];

function isTyping(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  if (!el) return false;
  return el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName);
}

/**
 * Global shortcuts: "g" then a letter jumps to a page, "?" opens the cheat sheet.
 * Renders a small topbar button that opens the same sheet.
 */
export function Shortcuts() {
  const router = useRouter();
  const [open, setOpen] = useState(false);

  useEffect(() => {
    let pendingG = 0;
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || isTyping(e.target)) return;
      if (document.querySelector('[role="dialog"]') && e.key !== "?") return;
      if (e.key === "?") {
        e.preventDefault();
        setOpen((v) => !v);
        return;
      }
      if (pendingG && Date.now() - pendingG < 1000) {
        pendingG = 0;
        const dest = GOTO[e.key.toLowerCase()];
        if (dest) {
          e.preventDefault();
          router.push(dest.href);
        }
        return;
      }
      pendingG = e.key === "g" ? Date.now() : 0;
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [router]);

  return (
    <>
      <Button
        isIconOnly
        variant="ghost"
        size="sm"
        className="hidden text-muted sm:inline-flex"
        aria-label="Keyboard shortcuts"
        onPress={() => setOpen(true)}
      >
        <Keyboard className="size-4" strokeWidth={1.75} />
      </Button>
      <Modal.Backdrop isOpen={open} onOpenChange={setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-[420px]">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Keyboard shortcuts</Modal.Heading>
            </Modal.Header>
            <Modal.Body className="pb-6">
              <Group title="General" rows={GENERAL} />
              <Group
                title="Go to"
                rows={Object.entries(GOTO).map(([key, d]) => [["g", key], d.label] as [string[], string])}
              />
            </Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </>
  );
}

function Group({ title, rows }: { title: string; rows: [string[], string][] }) {
  return (
    <section className="mt-4 first:mt-1">
      <h3 className="mb-2 font-mono text-[10px] uppercase tracking-wider text-muted">{title}</h3>
      <ul className="divide-y divide-border rounded-md border border-border">
        {rows.map(([keys, label]) => (
          <li key={label} className="flex items-center justify-between px-3 py-2 text-sm">
            <span>{label}</span>
            <span className="flex items-center gap-1">
              {keys.map((k, i) => (
                <kbd
                  key={i}
                  className="min-w-5 rounded border border-border bg-surface-secondary px-1.5 py-px text-center font-mono text-[11px] text-muted"
                >
                  {k}
                </kbd>
              ))}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
