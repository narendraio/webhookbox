import { Construction } from "lucide-react";
import { EmptyState } from "@/components/ui";

// Shown for sections whose backend lands in a later build phase (see tasks.md).
export function PendingSection({ phase }: { phase: number }) {
  return (
    <EmptyState
      icon={<Construction className="size-8" />}
      title="Not available yet"
      description={`This section is implemented in Phase ${phase} of the build plan.`}
    />
  );
}
