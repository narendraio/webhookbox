"use client";

import { Button, Spinner, toast } from "@heroui/react";
import { Users } from "lucide-react";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { EmptyState } from "@/components/ui";
import { api, errorMessage } from "@/lib/api";
import type { Invitation } from "@/lib/types";
import { useSession } from "@/stores/session";

export default function InvitePage() {
  const { token } = useParams<{ token: string }>();
  const router = useRouter();
  const user = useSession((s) => s.user);
  const load = useSession((s) => s.load);
  const setCurrentProject = useSession((s) => s.setCurrentProject);
  const [inv, setInv] = useState<{ invitation: Invitation; email_matches: boolean } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  useEffect(() => {
    api<{ invitation: Invitation; email_matches: boolean }>(`/invitations/${encodeURIComponent(token)}`).then(setInv, (err) =>
      setError(errorMessage(err)),
    );
  }, [token]);

  if (error) return <EmptyState icon={<Users className="size-5" />} title="Invitation unavailable" description={error} />;
  if (!inv)
    return (
      <div className="grid place-items-center py-24">
        <Spinner aria-label="Loading invitation" />
      </div>
    );

  const accept = async () => {
    setPending(true);
    try {
      const r = await api<{ project_id: string }>(`/invitations/${encodeURIComponent(token)}/accept`, { method: "POST" });
      await load();
      setCurrentProject(r.project_id);
      toast.success(`Joined ${inv.invitation.project_name}`);
      router.push("/");
    } catch (err) {
      toast.danger(errorMessage(err));
      setPending(false);
    }
  };

  return (
    <div className="mx-auto max-w-md rounded-lg border border-border bg-surface p-8 text-center">
      <div className="mx-auto mb-4 grid size-11 place-items-center rounded-lg border border-border">
        <Users className="size-5 text-accent" />
      </div>
      <h1 className="text-xl font-semibold">Join {inv.invitation.project_name}</h1>
      <p className="mt-2 text-sm text-muted">
        You were invited as <span className="text-foreground">{inv.invitation.role}</span>.
      </p>
      {inv.email_matches ? (
        <Button className="mt-6" fullWidth isPending={pending} onPress={accept}>
          Accept invitation
        </Button>
      ) : (
        <p className="mt-6 rounded-md border border-warning/40 bg-warning/10 px-3 py-2 text-sm">
          This invitation was sent to <b>{inv.invitation.email}</b>, but you are signed in as <b>{user?.email}</b>. Sign in
          with the invited address to accept it.
        </p>
      )}
    </div>
  );
}
