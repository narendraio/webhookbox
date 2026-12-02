import { Hammer } from "lucide-react";
import { EmptyState } from "@/components/ui";

// Shown for sections whose backend lands in a later build phase (see tasks.md).
export function PendingSection({ phase }: { phase: number }) {
  return (
    <EmptyState
      icon={<Hammer className="size-5" strokeWidth={1.75} />}
      title="Coming soon"
      description={`This section ships in Phase ${phase} of the build plan.`}
    />
  );
}
