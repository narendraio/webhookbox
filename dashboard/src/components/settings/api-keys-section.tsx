"use client";

import { AlertDialog, Button, Chip, Form, Input, TextField, toast } from "@heroui/react";
import { KeyRound, TriangleAlert } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { CopyButton, Section, formatDate } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import type { ApiKey, CreatedApiKey, ListResponse } from "@/lib/types";

function keyStatus(k: ApiKey): { label: string; color: "success" | "danger" | "warning" } {
  if (k.revoked_at) return { label: "revoked", color: "danger" };
  if (k.expires_at && new Date(k.expires_at) < new Date()) return { label: "expired", color: "warning" };
  return { label: "active", color: "success" };
}

export function ApiKeysSection({ projectId }: { projectId: string }) {
  const [keys, setKeys] = useState<ApiKey[] | null>(null);
  const [name, setName] = useState("");
  const [creating, setCreating] = useState(false);
  const [created, setCreated] = useState<CreatedApiKey | null>(null);

  const refresh = useCallback(() => {
    api<ListResponse<ApiKey>>(`/projects/${projectId}/api-keys`)
      .then((r) => setKeys(r.data))
      .catch((err) => toast.danger(errorMessage(err)));
  }, [projectId]);

  useEffect(refresh, [refresh]);

  async function revoke(key: ApiKey) {
    try {
      await api<void>(`/projects/${projectId}/api-keys/${key.id}`, { method: "DELETE" });
      toast.success(`Revoked “${key.name}”`);
      refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  }

  return (
    <Section
      title="API keys"
      description={
        <>
          Project-scoped keys for scripts and CI. Send as{" "}
          <code className="text-xs text-foreground">Authorization: Bearer wbk_…</code>
        </>
      }
      hint="Keys are shown once and stored only as a hash."
    >
      <Form
        className="flex flex-col gap-2 sm:flex-row"
        onSubmit={async (e) => {
          e.preventDefault();
          setCreating(true);
          try {
            const k = await api<CreatedApiKey>(`/projects/${projectId}/api-keys`, { method: "POST", body: { name } });
            setCreated(k);
            setName("");
            refresh();
          } catch (err) {
            toast.danger(errorMessage(err));
          } finally {
            setCreating(false);
          }
        }}
      >
        <TextField className="sm:w-80" aria-label="Key name" value={name} onChange={setName} isRequired maxLength={100}>
          <Input placeholder="Key name, e.g. GitHub Actions" />
        </TextField>
        <Button type="submit" variant="secondary" isPending={creating} isDisabled={!name.trim()}>
          Create key
        </Button>
      </Form>

      {created && (
        <div className="mt-4 rounded-md border border-accent/40 bg-accent/5 p-4">
          <p className="flex items-center gap-2 text-sm font-medium">
            <TriangleAlert className="size-4 text-accent" />
            Copy this key now. It won&apos;t be shown again.
          </p>
          <div className="mt-3 flex items-center gap-1 rounded-md border border-border bg-background py-1 pl-3 pr-1">
            <code className="min-w-0 flex-1 truncate text-xs">{created.key}</code>
            <CopyButton value={created.key} label="Copy API key" />
          </div>
          <Button size="sm" variant="ghost" className="mt-2" onPress={() => setCreated(null)}>
            I&apos;ve saved it
          </Button>
        </div>
      )}

      <div className="mt-5 overflow-hidden rounded-md border border-border">
        <div className="hidden grid-cols-[1.2fr_1fr_90px_1fr_1fr_88px] gap-3 border-b border-border bg-surface-secondary/50 px-4 py-2 font-mono text-[10px] uppercase tracking-wider text-muted md:grid">
          <span>Name</span>
          <span>Key</span>
          <span>Status</span>
          <span>Last used</span>
          <span>Created</span>
          <span />
        </div>
        {keys === null && <p className="px-4 py-6 text-center text-sm text-muted">Loading…</p>}
        {keys?.length === 0 && (
          <div className="flex flex-col items-center gap-2 px-4 py-8 text-center text-sm text-muted">
            <KeyRound className="size-5" strokeWidth={1.75} />
            No API keys yet
          </div>
        )}
        <ul className="divide-y divide-border">
          {keys?.map((k) => {
            const status = keyStatus(k);
            return (
              <li
                key={k.id}
                className="grid grid-cols-2 items-center gap-x-3 gap-y-1 px-4 py-3 text-[13px] md:grid-cols-[1.2fr_1fr_90px_1fr_1fr_88px]"
              >
                <span className="truncate font-medium">{k.name}</span>
                <code className="truncate text-xs text-muted">{k.prefix}…</code>
                <span>
                  <Chip size="sm" variant="soft" color={status.color}>
                    {status.label}
                  </Chip>
                </span>
                <span className="text-muted">{formatDate(k.last_used_at)}</span>
                <span className="text-muted">{formatDate(k.created_at)}</span>
                <span className="text-right">
                  {!k.revoked_at && <RevokeButton apiKey={k} onConfirm={() => revoke(k)} />}
                </span>
              </li>
            );
          })}
        </ul>
      </div>
    </Section>
  );
}

function RevokeButton({ apiKey, onConfirm }: { apiKey: ApiKey; onConfirm: () => void }) {
  return (
    <AlertDialog>
      <Button size="sm" variant="ghost" className="text-danger">
        Revoke
      </Button>
      <AlertDialog.Backdrop>
        <AlertDialog.Container>
          <AlertDialog.Dialog className="sm:max-w-[420px]">
            <AlertDialog.Header>
              <AlertDialog.Icon status="danger" />
              <AlertDialog.Heading>Revoke “{apiKey.name}”?</AlertDialog.Heading>
            </AlertDialog.Header>
            <AlertDialog.Body>
              <p>Requests using this key will fail immediately. This cannot be undone.</p>
            </AlertDialog.Body>
            <AlertDialog.Footer>
              <Button slot="close" variant="tertiary">
                Cancel
              </Button>
              <Button slot="close" variant="danger" onPress={onConfirm}>
                Revoke key
              </Button>
            </AlertDialog.Footer>
          </AlertDialog.Dialog>
        </AlertDialog.Container>
      </AlertDialog.Backdrop>
    </AlertDialog>
  );
}
