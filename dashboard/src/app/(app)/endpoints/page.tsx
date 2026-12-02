import type { Metadata } from "next";
import { PageHeader } from "@/components/ui";
import { PendingSection } from "@/components/pending-section";

export const metadata: Metadata = { title: "Endpoints" };

export default function Page() {
  return (
    <>
      <PageHeader eyebrow="Capture" title="Endpoints" description="Create endpoints with unique URLs and capture incoming requests." />
      <PendingSection phase={2} />
    </>
  );
}
