"use client";

import { Button, Spinner } from "@heroui/react";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { errorMessage } from "@/lib/api";
import { useLive } from "@/stores/live";
import { useSession } from "@/stores/session";
import { Sidebar } from "./sidebar";
import { Topbar } from "./topbar";
import { UnreadTitle } from "./unread-title";

export function AppShell({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const status = useSession((s) => s.status);
  const load = useSession((s) => s.load);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const currentProjectId = useSession((s) => s.currentProjectId);
  const connectLive = useLive((s) => s.connect);
  const disconnectLive = useLive((s) => s.disconnect);

  // One live connection per tab, following the selected project.
  useEffect(() => {
    if (status === "authenticated" && currentProjectId) connectLive(currentProjectId);
    else disconnectLive();
  }, [status, currentProjectId, connectLive, disconnectLive]);

  useEffect(() => {
    if (status === "idle") {
      load().catch((err) => setLoadError(errorMessage(err)));
    }
  }, [status, load]);

  useEffect(() => {
    if (status === "anonymous") {
      router.replace(pathname === "/" ? "/login" : `/login?next=${encodeURIComponent(pathname)}`);
    }
  }, [status, router, pathname]);

  if (status !== "authenticated") {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center gap-4">
        {loadError ? (
          <>
            <p className="text-sm text-muted">{loadError}</p>
            <Button
              variant="secondary"
              onPress={() => {
                setLoadError(null);
                load().catch((err) => setLoadError(errorMessage(err)));
              }}
            >
              Retry
            </Button>
          </>
        ) : (
          <Spinner aria-label="Loading" />
        )}
      </div>
    );
  }

  return (
    <div className="flex min-h-screen">
      <UnreadTitle />
      <Sidebar className="hidden md:flex" />
      {mobileNavOpen && (
        <div className="fixed inset-0 z-40 md:hidden">
          <button
            aria-label="Close navigation"
            className="absolute inset-0 bg-black/50"
            onClick={() => setMobileNavOpen(false)}
          />
          <Sidebar className="relative z-10 flex h-full" onNavigate={() => setMobileNavOpen(false)} />
        </div>
      )}
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar onOpenNav={() => setMobileNavOpen(true)} />
        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 md:px-10 md:py-10">{children}</main>
      </div>
    </div>
  );
}
