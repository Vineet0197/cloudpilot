import type { ApprovalStatus, IncidentStatus, InvestigationStatus, Risk, Severity, WorkflowRunStatus } from "@/lib/types";

type ChipTone = "blue" | "green" | "amber" | "red" | "gray" | "cyan";

const severityTone: Record<Severity, ChipTone> = {
  SEV1: "red",
  SEV2: "amber",
  SEV3: "blue",
  SEV4: "gray"
};

const riskTone: Record<Risk, ChipTone> = {
  low: "green",
  medium: "amber",
  high: "red"
};

const statusTone: Record<IncidentStatus | InvestigationStatus | ApprovalStatus | WorkflowRunStatus, ChipTone> = {
  open: "blue",
  investigating: "cyan",
  awaiting_approval: "amber",
  resolved: "green",
  closed: "gray",
  pending: "gray",
  running: "cyan",
  awaiting_review: "amber",
  completed: "green",
  failed: "red",
  approved: "green",
  rejected: "red",
  executed: "green"
};

export function StatusChip({ label, tone }: { label: string; tone: ChipTone }) {
  return <span className={`chip chip-${tone}`}>{label.replaceAll("_", " ")}</span>;
}

export function SeverityChip({ severity }: { severity: Severity }) {
  return <StatusChip label={severity} tone={severityTone[severity]} />;
}

export function RiskChip({ risk }: { risk: Risk }) {
  return <StatusChip label={risk} tone={riskTone[risk]} />;
}

export function StateChip({ state }: { state: IncidentStatus | InvestigationStatus | ApprovalStatus | WorkflowRunStatus }) {
  return <StatusChip label={state} tone={statusTone[state]} />;
}
