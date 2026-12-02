"use client";

import { Alert, AlertDialog, Button, Card, Chip, Form, Input, Label, Table, TextField, toast } from "@heroui/react";
import { KeyRound } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { CopyButton, EmptyState, formatDate } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import type { ApiKey, CreatedApiKey, ListResponse } from "@/lib/types";

function keyStatus(k: ApiKey): { label: string; color: "success" | "danger" | "warning" } {
  if (k.revoked_at) return { label: "Revoked", color: "danger" };
  if (k.expires_at && new Date(k.expires_at) < new Date()) return { label: "Expired", color: "warning" };
  return { label: "Active", color: "success" };
}

export function ApiKeysCard({ projectId }: { projectId: string }) {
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
    <Card>
      <Card.Header>
        <Card.Title>API keys</Card.Title>
        <Card.Description>
          Project-scoped keys for scripts and CI. Send as <code>Authorization: Bearer wbk_…</code>.
        </Card.Description>
      </Card.Header>
      <Card.Content className="flex flex-col gap-4">
        <Form
          className="flex flex-col gap-3 sm:flex-row sm:items-end"
          onSubmit={async (e) => {
            e.preventDefault();
            setCreating(true);
            try {
              const k = await api<CreatedApiKey>(`/projects/${projectId}/api-keys`, {
                method: "POST",
                body: { name },
              });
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
          <TextField className="sm:w-80" value={name} onChange={setName} isRequired maxLength={100}>
            <Label>Key name</Label>
            <Input placeholder="GitHub Actions" />
          </TextField>
          <Button type="submit" variant="secondary" isPending={creating} isDisabled={!name.trim()}>
            Create key
          </Button>
        </Form>

        {created && (
          <Alert status="success">
            <Alert.Indicator />
            <Alert.Content>
              <Alert.Title>Copy your new key now — it will not be shown again</Alert.Title>
              <Alert.Description>
                <span className="mt-2 flex items-center gap-2">
                  <code className="break-all rounded bg-surface-secondary px-2 py-1 text-xs text-foreground">
                    {created.key}
                  </code>
                  <CopyButton value={created.key} label="Copy API key" />
                </span>
              </Alert.Description>
            </Alert.Content>
            <Button size="sm" variant="ghost" onPress={() => setCreated(null)}>
              Done
            </Button>
          </Alert>
        )}

        {keys && keys.length === 0 && (
          <EmptyState icon={<KeyRound className="size-6" />} title="No API keys yet" />
        )}
        {keys && keys.length > 0 && (
          <Table>
            <Table.ScrollContainer>
              <Table.Content aria-label="API keys" className="min-w-[640px]">
                <Table.Header>
                  <Table.Column isRowHeader>Name</Table.Column>
                  <Table.Column>Key</Table.Column>
                  <Table.Column>Status</Table.Column>
                  <Table.Column>Last used</Table.Column>
                  <Table.Column>Created</Table.Column>
                  <Table.Column>
                    <span className="sr-only">Actions</span>
                  </Table.Column>
                </Table.Header>
                <Table.Body>
                  {keys.map((k) => {
                    const status = keyStatus(k);
                    return (
                      <Table.Row key={k.id} id={k.id}>
                        <Table.Cell>{k.name}</Table.Cell>
                        <Table.Cell>
                          <code className="text-xs">{k.prefix}…</code>
                        </Table.Cell>
                        <Table.Cell>
                          <Chip size="sm" variant="soft" color={status.color}>
                            {status.label}
                          </Chip>
                        </Table.Cell>
                        <Table.Cell>{formatDate(k.last_used_at)}</Table.Cell>
                        <Table.Cell>{formatDate(k.created_at)}</Table.Cell>
                        <Table.Cell className="text-right">
                          {!k.revoked_at && <RevokeButton apiKey={k} onConfirm={() => revoke(k)} />}
                        </Table.Cell>
                      </Table.Row>
                    );
                  })}
                </Table.Body>
              </Table.Content>
            </Table.ScrollContainer>
          </Table>
        )}
      </Card.Content>
    </Card>
  );
}

function RevokeButton({ apiKey, onConfirm }: { apiKey: ApiKey; onConfirm: () => void }) {
  return (
    <AlertDialog>
      <Button size="sm" variant="danger-soft">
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
