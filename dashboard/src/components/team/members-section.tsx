"use client";

import { Button, Chip, Form, Input, TextField, toast } from "@heroui/react";
import { Link2, UserMinus } from "lucide-react";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { CopyButton, Section, formatDate } from "@/components/ui";
import { MiniSelect } from "@/components/ui-select";
import { api, errorMessage } from "@/lib/api";
import type { Invitation, Member, ProjectRole } from "@/lib/types";
import { useSession } from "@/stores/session";

const ROLE_HELP: Record<ProjectRole, string> = {
  owner: "Full access, including members, API keys and deleting the project",
  editor: "Manage endpoints, rules, alerts and events",
  viewer: "Read-only access",
};

export function MembersSection({ projectId, isOwner }: { projectId: string; isOwner: boolean }) {
  const router = useRouter();
  const me = useSession((s) => s.user);
  const load = useSession((s) => s.load);
  const [members, setMembers] = useState<Member[]>([]);
  const [invitations, setInvitations] = useState<Invitation[]>([]);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<"editor" | "viewer">("editor");
  const [pending, setPending] = useState(false);
  const [inviteUrl, setInviteUrl] = useState<string | null>(null);
  const base = `/projects/${projectId}`;

  const refresh = useCallback(() => {
    api<{ members: Member[]; invitations: Invitation[] }>(`${base}/members`)
      .then((r) => {
        setMembers(r.members);
        setInvitations(r.invitations);
      })
      .catch((err) => toast.danger(errorMessage(err)));
  }, [base]);

  useEffect(refresh, [refresh]);

  const invite = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setPending(true);
    try {
      const r = await api<{ added: boolean; invite_url?: string }>(`${base}/members`, {
        method: "POST",
        body: { email, role },
      });
      if (r.added) {
        toast.success(`${email} was added`);
        setInviteUrl(null);
      } else {
        setInviteUrl(r.invite_url ?? null);
      }
      setEmail("");
      refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    } finally {
      setPending(false);
    }
  };

  const changeRole = async (m: Member, r: ProjectRole) => {
    try {
      await api(`${base}/members/${m.user_id}`, { method: "PATCH", body: { role: r } });
      refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  const remove = async (m: Member) => {
    const leaving = m.user_id === me?.id;
    try {
      await api(`${base}/members/${m.user_id}`, { method: "DELETE" });
      if (leaving) {
        toast.success("You left the project");
        await load();
        router.push("/");
      } else refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  const revokeInvite = async (inv: Invitation) => {
    try {
      await api(`${base}/invitations/${inv.id}`, { method: "DELETE" });
      refresh();
    } catch (err) {
      toast.danger(errorMessage(err));
    }
  };

  return (
    <Section
      title="Members"
      description="Invite teammates to this project. Existing WebhookBox users are added immediately; others get an invitation link."
      hint={isOwner ? "Invitation links expire after 7 days and only work for the invited email." : "Only owners can manage members."}
    >
      {isOwner && (
        <Form className="mb-5 flex flex-col gap-2 sm:flex-row" onSubmit={invite}>
          <TextField aria-label="Email" type="email" className="sm:w-72" value={email} onChange={setEmail} isRequired>
            <Input placeholder="teammate@company.com" />
          </TextField>
          <MiniSelect
            label="Role"
            className="w-32"
            value={role}
            onChange={setRole}
            options={[
              ["editor", "Editor"],
              ["viewer", "Viewer"],
            ]}
          />
          <Button type="submit" variant="secondary" isPending={pending} isDisabled={!email.trim()}>
            Invite
          </Button>
        </Form>
      )}

      {inviteUrl && (
        <div className="mb-5 rounded-md border border-accent/40 bg-accent/5 p-3 text-sm">
          <p className="flex items-center gap-2 font-medium">
            <Link2 className="size-4 text-accent" /> Send this invitation link to your teammate
          </p>
          <div className="mt-2 flex items-center gap-1 rounded-md border border-border bg-background py-1 pl-3 pr-1">
            <code className="min-w-0 flex-1 truncate text-xs">{inviteUrl}</code>
            <CopyButton value={inviteUrl} label="Copy invitation link" />
          </div>
        </div>
      )}

      <ul className="divide-y divide-border overflow-hidden rounded-md border border-border">
        {members.map((m) => {
          const isMe = m.user_id === me?.id;
          return (
            <li key={m.user_id} className="flex flex-wrap items-center gap-3 px-4 py-3 text-[13px]">
              <span className="grid size-8 shrink-0 place-items-center rounded-full bg-surface-tertiary font-mono text-[11px]">
                {(m.name || m.email).slice(0, 2).toUpperCase()}
              </span>
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">
                  {m.name || m.email} {isMe && <span className="text-muted">(you)</span>}
                </span>
                <span className="block truncate text-xs text-muted">{m.email}</span>
              </span>
              {isOwner ? (
                <MiniSelect
                  label={`Role for ${m.email}`}
                  className="w-28"
                  value={m.role}
                  onChange={(r) => changeRole(m, r)}
                  options={[
                    ["owner", "Owner"],
                    ["editor", "Editor"],
                    ["viewer", "Viewer"],
                  ]}
                />
              ) : (
                <Chip size="sm" variant="soft">
                  {m.role}
                </Chip>
              )}
              {(isOwner || isMe) && (
                <Button
                  size="sm"
                  variant="ghost"
                  className="text-danger"
                  aria-label={isMe ? "Leave project" : `Remove ${m.email}`}
                  onPress={() => remove(m)}
                >
                  <UserMinus className="size-4" /> {isMe ? "Leave" : "Remove"}
                </Button>
              )}
            </li>
          );
        })}
        {invitations.map((inv) => (
          <li key={inv.id} className="flex flex-wrap items-center gap-3 px-4 py-3 text-[13px]">
            <span className="grid size-8 shrink-0 place-items-center rounded-full border border-dashed border-border text-muted">?</span>
            <span className="min-w-0 flex-1">
              <span className="block truncate">{inv.email}</span>
              <span className="block text-xs text-muted">Invited · expires {formatDate(inv.expires_at)}</span>
            </span>
            <Chip size="sm" variant="soft" color="warning">
              pending {inv.role}
            </Chip>
            <Button size="sm" variant="ghost" onPress={() => revokeInvite(inv)}>
              Revoke
            </Button>
          </li>
        ))}
      </ul>
      <dl className="mt-4 grid gap-1 text-xs text-muted">
        {(Object.keys(ROLE_HELP) as ProjectRole[]).map((r) => (
          <div key={r} className="flex gap-2">
            <dt className="w-14 font-mono uppercase">{r}</dt>
            <dd>{ROLE_HELP[r]}</dd>
          </div>
        ))}
      </dl>
    </Section>
  );
}
