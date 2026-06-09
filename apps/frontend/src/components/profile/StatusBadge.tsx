import { Badge } from "@/components/ui/badge";
import type { EmulatorStatus } from "@/types";

const STATUS_CONFIG: Record<
  EmulatorStatus,
  { label: string; variant: "success" | "warning" | "destructive" | "secondary" | "info" }
> = {
  running: { label: "Running", variant: "success" },
  booting: { label: "Booting", variant: "warning" },
  stopped: { label: "Stopped", variant: "secondary" },
  creating: { label: "Creating", variant: "info" },
  failed: { label: "Failed", variant: "destructive" },
};

export function EmulatorStatusBadge({ status }: { status: EmulatorStatus }) {
  const config = STATUS_CONFIG[status] ?? { label: status, variant: "secondary" as const };
  return (
    <Badge variant={config.variant} className="gap-1">
      {(status === "running" || status === "booting") && (
        <span className="h-1.5 w-1.5 rounded-full bg-current animate-pulse" />
      )}
      {config.label}
    </Badge>
  );
}
