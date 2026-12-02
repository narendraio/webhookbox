import type { Metadata } from "next";
import { PageHeader } from "@/components/ui";
import { PendingSection } from "@/components/pending-section";

export const metadata: Metadata = { title: "Event History" };

export default function Page() {
  return (
    <>
      <PageHeader eyebrow="Inspect" title="Event History" description="Search, filter and inspect every captured request." />
      <PendingSection phase={3} />
    </>
  );
}
