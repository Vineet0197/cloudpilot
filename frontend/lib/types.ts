export type IncidentStatus = "open" | "investigating" | "awaiting_approval" | "resolved" | "closed";
export type InvestigationStatus = "pending" | "running" | "awaiting_approval" | "completed" | "failed";
export type Severity = "SEV1" | "SEV2" | "SEV3" | "SEV4";
export type Risk = "low" | "medium" | "high";
export type ApprovalStatus = "pending" | "approved" | "rejected" | "executed" | "failed";

export interface ApiEnvelope<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
  };
}

export interface Session {
  actor: string;
  apiKey: string;
  email: string;
  role: "operator" | "admin";
  service_ids: string[];
}

export interface AuthUserResponse {
  id: string;
  name: string;
  email: string;
  role: "operator" | "admin";
  api_key: string;
  service_ids: string[];
  created_at: string;
}

export interface ServiceProfile {
  id: string;
  name: string;
  environment: string;
  namespace: string;
  selectors: Record<string, string>;
  pack_ids: string[];
  signals?: Record<string, string>;
  metadata?: Record<string, string>;
}

export interface CreateServiceInput {
  id: string;
  name: string;
  environment: string;
  namespace: string;
  selectors: Record<string, string>;
  pack_ids: string[];
  signals?: Record<string, string>;
  metadata?: Record<string, string>;
}

export interface Incident {
  id: string;
  title: string;
  summary: string;
  source: string;
  severity: Severity;
  service_id: string;
  environment: string;
  time_window: string;
  status: IncidentStatus;
  created_at: string;
  updated_at: string;
}

export interface Evidence {
  id?: string;
  source?: string;
  query?: string;
  raw_ref?: string;
  rawRef?: string;
  summary?: string;
  severity?: "info" | "warning" | "critical";
  confidence?: number;
}

export interface Hypothesis {
  id?: string;
  statement?: string;
  confidence?: number;
  supporting_evidence_ids?: string[];
  supportingEvidenceIDs?: string[];
  contradicting_evidence_ids?: string[];
  contradictingEvidenceIDs?: string[];
}

export interface TimelineEvent {
  id?: string;
  step?: string;
  status?: string;
  title?: string;
  detail?: string;
  created_at?: string;
  createdAt?: string;
}

export interface Investigation {
  id: string;
  incident_id: string;
  service_id: string;
  environment: string;
  pack_ids: string[];
  status: InvestigationStatus;
  current_step: string;
  started_by: string;
  timeline: TimelineEvent[];
  evidence: Evidence[];
  hypotheses: Hypothesis[];
  started_at: string;
  updated_at: string;
  completed_at?: string;
  failure?: string;
}

export interface RemediationAction {
  id: string;
  remediation_id: string;
  type: string;
  target: string;
  payload: Record<string, unknown>;
  dry_run_result: string;
  approval_status: ApprovalStatus;
  result: string;
  approved_by: string;
  approved_at?: string;
  executed_at?: string;
}

export interface RemediationPlan {
  id: string;
  title: string;
  risk: Risk;
  blast_radius: string;
  steps: string[];
  rollback: string;
  requires_approval: boolean;
  actions: RemediationAction[];
}

export interface ActionResult {
  action_id: string;
  status: ApprovalStatus;
  message: string;
  external_id: string;
}

export interface IncidentReport {
  incident_id: string;
  investigation_id: string;
  format: "markdown" | "json";
  content: string;
  content_type: string;
  file_name: string;
}

export type WorkflowRunStatus = "running" | "awaiting_review" | "completed" | "failed";
export type WorkflowEventStatus = "started" | "retrying" | "completed" | "failed" | "info";

export interface WorkflowRun {
  id: string;
  investigation_id: string;
  actor: string;
  status: WorkflowRunStatus;
  current_step: string;
  report_file_name?: string;
  failure?: string;
  started_at: string;
  updated_at: string;
  completed_at?: string;
}

export interface WorkflowEvent {
  id: string;
  run_id: string;
  step: string;
  status: WorkflowEventStatus;
  message: string;
  detail?: string;
  attempt: number;
  created_at: string;
}

export interface CreateIncidentInput {
  title: string;
  summary: string;
  source: string;
  severity: Severity;
  service_id: string;
  environment: string;
  time_window: string;
}

export interface DashboardMetrics {
  services: number;
  activeIncidents: number;
  awaitingApproval: number;
  investigationsRunning: number;
}

export type ViewState = "idle" | "loading" | "ready" | "empty" | "error";
