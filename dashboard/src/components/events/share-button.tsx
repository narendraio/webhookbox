"use client";

import { Button, Modal, Switch, toast } from "@heroui/react";
import { Share2, Trash2 } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { CopyButton, formatDate } from "@/components/ui";
import { MiniSelect } from "@/components/ui-select";
import { api, errorMessage } from "@/lib/api";
import type { EventDetail, ListResponse, Share } from "@/lib/types";

const EXPIRY = [
  ["1", "1 hour"],
  ["24", "24 hours"],
  ["168", "7 days"],
  ["720", "30 days"],
] as const;

export function ShareButton({ projectId, event }: { projectId: string; event: EventDetail }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button size="sm" variant="ghost" onPress={() => setOpen(true)}>
        <Share2 className="size-3.5" /> Share
      </Button>
      <Modal.Backdrop isOpen={open} onOpenChange={setOpen}>
        <Modal.Container>
          <Modal.Dialog className="sm:max-w-[480px]">
            <Modal.CloseTrigger />
            <Modal.Header>
              <Modal.Heading>Share this request</Modal.Heading>
            </Modal.Header>
            <Modal.Body>{open && <ShareBody projectId={projectId} event={event} />}</Modal.Body>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </>
  );
}

function ShareBody({ projectId, event }: { projectId: string; event: EventDetail }) {
  const [expiry, setExpiry] = useState<(typeof EXPIRY)[number][0]>("24");
  const [redact, setRedact] = useState(true);
  const [pending, setPending] = useState(false);
  const [url, setUrl] = useState<string | null>(null);
  const [shares, setShares] = useState<Share[]>([]);
  const base = `/projects/${projectId}`;

  const refresh = useCallback(() => {
    api<ListResponse<Share>>(`${base}/events/${event.id}/shares`).then((r) => setShares(r.data), () => undefined);
  }, [base, event.id]);
  useEffect(refresh, [refresh]);

  const create = async () => {
    setPending(true);
    try {
      const r = await api<{ url: string }>(`${base}/events/${event.id}/shares`, {
        method: "POST",
        body: { expires_in_hours: Number(expiry), redact_sensitive: redact },
      });
      setUrl(r.url);
      refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setPending(false);
    }
  };

  const revoke = async (id: string) => {
    try {
      await api(`${base}/shares/${id}`, { method: "DELETE" });
      refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  return (
    <div className="flex flex-col gap-4 pb-2">
      <p className="text-sm text-muted">
        Anyone with the link can view this request read-only, without signing in. The sender&apos;s IP is never shown.
      </p>
      <div className="flex flex-wrap items-center gap-3">
        <MiniSelect label="Expires after" className="w-36" value={expiry} onChange={setExpiry} options={EXPIRY} />
        <Switch size="sm" isSelected={redact} onChange={setRedact}>
          <Switch.Content>
            <Switch.Control>
              <Switch.Thumb />
            </Switch.Control>
            <span className="text-[13px]">Hide auth, cookie and signature headers</span>
          </Switch.Content>
        </Switch>
      </div>
      <Button onPress={create} isPending={pending} className="w-fit">
        Create link
      </Button>
      {url && (
        <div className="flex items-center gap-1 rounded-md border border-accent/40 bg-accent/5 py-1 pl-3 pr-1">
          <code className="min-w-0 flex-1 truncate text-xs">{url}</code>
          <CopyButton value={url} label="Copy share link" />
        </div>
      )}
      {shares.length > 0 && (
        <div>
          <p className="mb-1.5 font-mono text-[10px] uppercase tracking-wider text-muted">Active links</p>
          <ul className="divide-y divide-border rounded-md border border-border text-[13px]">
            {shares.map((s) => (
              <li key={s.id} className="flex items-center gap-2 px-3 py-2">
                <span className="flex-1">
                  Expires {formatDate(s.expires_at)}
                  {!s.redact_sensitive && <span className="ml-2 text-xs text-warning">unredacted</span>}
                </span>
                <Button isIconOnly size="sm" variant="ghost" aria-label="Revoke link" onPress={() => revoke(s.id)}>
                  <Trash2 className="size-4" />
                </Button>
              </li>
            ))}
          </ul>
          <p className="mt-1.5 text-xs text-muted">The full link is only shown when it is created.</p>
        </div>
      )}
    </div>
  );
}
