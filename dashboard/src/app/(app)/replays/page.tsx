import type { Metadata } from "next";
import { PageHeader } from "@/components/ui";
import { PendingSection } from "@/components/pending-section";

export const metadata: Metadata = { title: "Replays" };

export default function Page() {
  return (
    <>
      <PageHeader eyebrow="Deliver" title="Replays" description="Re-send captured events to any URL with retries." />
      <PendingSection phase={4} />
    </>
  );
}
