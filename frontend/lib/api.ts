import type {
  ActionResult,
  ApiEnvelope,
  AuthUserResponse,
  CreateServiceInput,
  CreateIncidentInput,
  Incident,
  IncidentReport,
  Investigation,
  RemediationAction,
  RemediationPlan,
  ServiceProfile,
  Session,
  Severity,
  WorkflowEvent,
  WorkflowRun
} from "./types";

const baseURL = process.env.NEXT_PUBLIC_CLOUDPILOT_API_URL ?? "http://localhost:8001";

export class CloudPilotApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: string
  ) {
    super(message);
    this.name = "CloudPilotApiError";
  }
}

export class CloudPilotApi {
  constructor(private readonly session: Session) {}

  async health() {
    return this.request<{ status: string; version: string; environment: string }>("/health");
  }

  async listServices() {
    return this.request<ServiceProfile[]>("/api/v1/services");
  }

  async createService(input: CreateServiceInput) {
    return this.request<ServiceProfile>("/api/v1/services", {
      method: "POST",
      body: JSON.stringify(input)
    });
  }

  async listIncidents(params: { service_id?: string; environment?: string; severity?: Severity; status?: string; limit?: number } = {}) {
    const query = toQuery(params);
    return this.request<Incident[]>(`/api/v1/incidents${query}`);
  }

  async getIncident(id: string) {
    return this.request<Incident>(`/api/v1/incidents/${encodeURIComponent(id)}`);
  }

  async createIncident(input: CreateIncidentInput) {
    return this.request<Incident>("/api/v1/incidents", {
      method: "POST",
      body: JSON.stringify({
        id: makeID("inc"),
        ...input
      })
    });
  }

  async getInvestigationByIncident(incidentID: string) {
    return this.request<Investigation>(`/api/v1/incident-investigations/${encodeURIComponent(incidentID)}`);
  }

  async startInvestigation(incident: Incident, service: ServiceProfile) {
    return this.request<Investigation>("/api/v1/investigations", {
      method: "POST",
      body: JSON.stringify({
        id: makeID("inv"),
        incident_id: incident.id,
        service_id: service.id,
        environment: service.environment,
        pack_ids: service.pack_ids,
        started_by: this.session.actor
      })
    });
  }

  async collectEvidence(investigationID: string) {
    return this.actorPost<Investigation>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/evidence`);
  }

  async rankHypotheses(investigationID: string) {
    return this.actorPost<Investigation>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/hypotheses/rank`);
  }

  async proposeRemediation(investigationID: string) {
    return this.actorPost<RemediationPlan[]>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/remediations`);
  }

  async listRemediations(investigationID: string) {
    return this.request<RemediationPlan[]>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/remediations`);
  }

  async startWorkflowRun(investigationID: string) {
    return this.actorPost<WorkflowRun>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/run`);
  }

  async getWorkflowRun(investigationID: string) {
    return this.request<WorkflowRun>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/run`);
  }

  async listWorkflowEvents(investigationID: string) {
    return this.request<WorkflowEvent[]>(`/api/v1/investigations/${encodeURIComponent(investigationID)}/events`);
  }

  async approveAction(actionID: string) {
    return this.actorPost<RemediationAction>(`/api/v1/remediation-actions/${encodeURIComponent(actionID)}/approve`);
  }

  async rejectAction(actionID: string, reason: string) {
    return this.request<RemediationAction>(`/api/v1/remediation-actions/${encodeURIComponent(actionID)}/reject`, {
      method: "POST",
      body: JSON.stringify({ actor: this.session.actor, reason })
    });
  }

  async dryRunAction(actionID: string) {
    return this.actorPost<ActionResult>(`/api/v1/remediation-actions/${encodeURIComponent(actionID)}/dry-run`);
  }

  async executeAction(actionID: string) {
    return this.actorPost<ActionResult>(`/api/v1/remediation-actions/${encodeURIComponent(actionID)}/execute`);
  }

  async buildReport(incidentID: string, investigationID: string, format: "markdown" | "json" = "markdown") {
    const query = toQuery({ incident_id: incidentID, investigation_id: investigationID, actor: this.session.actor, format });
    return this.request<IncidentReport>(`/api/v1/reports/incident${query}`);
  }

  private actorPost<T>(path: string) {
    return this.request<T>(path, {
      method: "POST",
      body: JSON.stringify({ actor: this.session.actor })
    });
  }

  private async request<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await fetch(`${baseURL}${path}`, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${this.session.apiKey}`,
        "X-Actor": this.session.actor,
        ...(init?.headers ?? {})
      }
    });

    const envelope = (await response.json().catch(() => undefined)) as ApiEnvelope<T> | undefined;
    if (!response.ok || !envelope?.success) {
      throw new CloudPilotApiError(envelope?.error?.message ?? `CloudPilot API returned ${response.status}`, response.status, envelope?.error?.code);
    }
    if (envelope.data === undefined) {
      throw new CloudPilotApiError("CloudPilot API returned no data.", response.status);
    }
    return envelope.data;
  }
}

export async function registerUser(payload: { name: string; email: string; password: string; service_ids: string[] }) {
  return publicRequest<AuthUserResponse>("/api/v1/auth/register", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function loginUser(payload: { email: string; password: string }) {
  return publicRequest<AuthUserResponse>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

async function publicRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${baseURL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {})
    }
  });
  const envelope = (await response.json().catch(() => undefined)) as ApiEnvelope<T> | undefined;
  if (!response.ok || !envelope?.success) {
    throw new CloudPilotApiError(envelope?.error?.message ?? `CloudPilot API returned ${response.status}`, response.status, envelope?.error?.code);
  }
  if (envelope.data === undefined) {
    throw new CloudPilotApiError("CloudPilot API returned no data.", response.status);
  }
  return envelope.data;
}

function toQuery(params: Record<string, string | number | undefined>) {
  const query = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== "") {
      query.set(key, String(value));
    }
  });
  const text = query.toString();
  return text ? `?${text}` : "";
}

function makeID(prefix: string) {
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`;
}
