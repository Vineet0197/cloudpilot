"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { CloudPilotApi, CloudPilotApiError } from "@/lib/api";
import type { ActionResult, CreateIncidentInput, CreateServiceInput, DashboardMetrics, Incident, IncidentReport, Investigation, RemediationAction, RemediationPlan, ServiceProfile, Session, ViewState, WorkflowEvent, WorkflowRun } from "@/lib/types";

function replaceAction(plans: RemediationPlan[], updated: RemediationAction) {
  return asArray(plans).map((plan) => ({
    ...plan,
    actions: asArray(plan.actions).map((action) => (action.id === updated.id ? updated : action))
  }));
}

function normalizeInvestigation(value: Investigation): Investigation {
  return {
    ...value,
    pack_ids: asArray(value.pack_ids),
    timeline: asArray(value.timeline),
    evidence: asArray(value.evidence),
    hypotheses: asArray(value.hypotheses)
  };
}

function normalizePlans(values: RemediationPlan[]): RemediationPlan[] {
  return asArray(values).map((plan) => ({
    ...plan,
    steps: asArray(plan.steps),
    actions: asArray(plan.actions)
  }));
}

function asArray<T>(value: T[] | null | undefined): T[] {
  return Array.isArray(value) ? value : [];
}

export function useOperationsDashboard(session?: Session) {
  const api = useMemo(() => (session ? new CloudPilotApi(session) : undefined), [session]);
  const [state, setState] = useState<ViewState>("idle");
  const [actionBusy, setActionBusy] = useState<string>();
  const [error, setError] = useState<string>();
  const [services, setServices] = useState<ServiceProfile[]>([]);
  const [selectedServiceID, setSelectedServiceID] = useState<string>();
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [selectedIncidentID, setSelectedIncidentID] = useState<string>();
  const [investigation, setInvestigation] = useState<Investigation>();
  const [plans, setPlans] = useState<RemediationPlan[]>([]);
  const [actionResult, setActionResult] = useState<ActionResult>();
  const [report, setReport] = useState<IncidentReport>();
  const [workflowRun, setWorkflowRun] = useState<WorkflowRun>();
  const [workflowEvents, setWorkflowEvents] = useState<WorkflowEvent[]>([]);

  const selectedService = useMemo(() => services.find((service) => service.id === selectedServiceID), [selectedServiceID, services]);
  const selectedIncident = useMemo(() => incidents.find((incident) => incident.id === selectedIncidentID), [incidents, selectedIncidentID]);

  const metrics = useMemo<DashboardMetrics>(() => ({
    services: services.length,
    activeIncidents: incidents.filter((incident) => incident.status !== "closed" && incident.status !== "resolved").length,
    awaitingApproval: asArray(plans).flatMap((plan) => asArray(plan.actions)).filter((action) => action.approval_status === "pending").length,
    investigationsRunning: investigation && ["pending", "running", "awaiting_approval"].includes(investigation.status) ? 1 : 0
  }), [incidents, investigation, plans, services.length]);

  const load = useCallback(async () => {
    if (!api) {
      return;
    }
    setState("loading");
    setError(undefined);
    try {
      const nextServices = await api.listServices();
      setServices(nextServices);
      setSelectedServiceID((current) => current ?? nextServices[0]?.id);
      setState(nextServices.length > 0 ? "ready" : "empty");
    } catch (err) {
      setServices([]);
      setIncidents([]);
      setInvestigation(undefined);
      setPlans([]);
      setReport(undefined);
      setWorkflowRun(undefined);
      setWorkflowEvents([]);
      setError(readError(err));
      setState("error");
    }
  }, [api]);

  const loadIncidents = useCallback(async (service: ServiceProfile) => {
    if (!api) {
      return;
    }
    setActionBusy("incidents");
    setError(undefined);
    try {
      const nextIncidents = await api.listIncidents({ service_id: service.id, environment: service.environment, limit: 50 });
      setIncidents(nextIncidents);
      setSelectedIncidentID((current) => current && nextIncidents.some((incident) => incident.id === current) ? current : nextIncidents[0]?.id);
      setInvestigation(undefined);
      setPlans([]);
      setActionResult(undefined);
      setReport(undefined);
      setWorkflowRun(undefined);
      setWorkflowEvents([]);
    } catch (err) {
      setError(readError(err));
      setIncidents([]);
    } finally {
      setActionBusy(undefined);
    }
  }, [api]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (selectedService) {
      void loadIncidents(selectedService);
    }
  }, [loadIncidents, selectedService]);

  async function run<T>(key: string, operation: () => Promise<T>, apply: (value: T) => void) {
    setActionBusy(key);
    setError(undefined);
    try {
      const value = await operation();
      apply(value);
    } catch (err) {
      setError(readError(err));
    } finally {
      setActionBusy(undefined);
    }
  }

  function selectService(serviceID: string) {
    setSelectedServiceID(serviceID);
    setSelectedIncidentID(undefined);
  }

  function selectIncident(incidentID: string) {
    setSelectedIncidentID(incidentID);
    setInvestigation(undefined);
    setPlans([]);
    setActionResult(undefined);
    setReport(undefined);
    setWorkflowRun(undefined);
    setWorkflowEvents([]);
  }

  function createIncident(input: CreateIncidentInput) {
    if (!api || !selectedService) {
      return;
    }
    void run("create-incident", () => api.createIncident(input), (created) => {
      setIncidents((current) => [created, ...current]);
      setSelectedIncidentID(created.id);
    });
  }

  function createService(input: CreateServiceInput) {
    if (!api) {
      return;
    }
    void run("create-service", () => api.createService(input), (created) => {
      setServices((current) => [created, ...current.filter((service) => service.id !== created.id)]);
      setSelectedServiceID(created.id);
      setState("ready");
    });
  }

  function startInvestigation() {
    if (!api || !selectedIncident || !selectedService) {
      return;
    }
    void run("start-investigation", () => api.startInvestigation(selectedIncident, selectedService), (value) => {
      setInvestigation(normalizeInvestigation(value));
      setWorkflowRun(undefined);
      setWorkflowEvents([]);
      setPlans([]);
      setReport(undefined);
    });
  }

  function startWorkflowRun() {
    if (!api || !selectedIncident || !selectedService) {
      return;
    }
    void run("workflow-run", async () => {
      const activeInvestigation = investigation ?? await api.startInvestigation(selectedIncident, selectedService);
      const normalized = normalizeInvestigation(activeInvestigation);
      const nextRun = await api.startWorkflowRun(normalized.id);
      const events = await api.listWorkflowEvents(normalized.id);
      return { investigation: normalized, run: nextRun, events };
    }, (value) => {
      setInvestigation(value.investigation);
      setWorkflowRun(value.run);
      setWorkflowEvents(value.events);
      setPlans([]);
      setReport(undefined);
    });
  }

  function loadInvestigation() {
    if (!api || !selectedIncident) {
      return;
    }
    void run("load-investigation", async () => {
      const nextInvestigation = normalizeInvestigation(await api.getInvestigationByIncident(selectedIncident.id));
      const [nextPlans, nextRun] = await Promise.all([
        api.listRemediations(nextInvestigation.id),
        api.getWorkflowRun(nextInvestigation.id).catch(() => undefined)
      ]);
      const nextEvents = nextRun ? await api.listWorkflowEvents(nextInvestigation.id) : [];
      return { investigation: nextInvestigation, plans: normalizePlans(nextPlans), run: nextRun, events: nextEvents };
    }, (value) => {
      setInvestigation(value.investigation);
      setPlans(value.plans);
      setWorkflowRun(value.run);
      setWorkflowEvents(value.events);
    });
  }

  function collectEvidence() {
    if (!api || !investigation) {
      return;
    }
    void run("collect-evidence", () => api.collectEvidence(investigation.id), (value) => setInvestigation(normalizeInvestigation(value)));
  }

  function rankHypotheses() {
    if (!api || !investigation) {
      return;
    }
    void run("rank-hypotheses", () => api.rankHypotheses(investigation.id), (value) => setInvestigation(normalizeInvestigation(value)));
  }

  function proposeRemediation() {
    if (!api || !investigation) {
      return;
    }
    void run("propose-remediation", () => api.proposeRemediation(investigation.id), (value) => setPlans(normalizePlans(value)));
  }

  useEffect(() => {
    if (!api || !selectedIncident || !investigation || !workflowRun || ["completed", "failed"].includes(workflowRun.status)) {
      return;
    }
    let cancelled = false;
    const refresh = async () => {
      try {
        const [nextRun, nextEvents, nextInvestigation, nextPlans] = await Promise.all([
          api.getWorkflowRun(investigation.id),
          api.listWorkflowEvents(investigation.id),
          api.getInvestigationByIncident(selectedIncident.id),
          api.listRemediations(investigation.id)
        ]);
        if (cancelled) {
          return;
        }
        setWorkflowRun(nextRun);
        setWorkflowEvents(nextEvents);
        setInvestigation(normalizeInvestigation(nextInvestigation));
        setPlans(normalizePlans(nextPlans));
        if (nextRun.status === "completed") {
          const nextReport = await api.buildReport(selectedIncident.id, investigation.id);
          if (!cancelled) {
            setReport(nextReport);
          }
        }
      } catch (err) {
        if (!cancelled) {
          setError(readError(err));
        }
      }
    };
    const timer = window.setInterval(refresh, 1000);
    void refresh();
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [api, investigation, selectedIncident, workflowRun]);

  function approveAction(actionID: string) {
    if (!api) {
      return;
    }
    void run(`approve-${actionID}`, () => api.approveAction(actionID), (action) => setPlans((current) => replaceAction(current, action)));
  }

  function rejectAction(actionID: string, reason: string) {
    if (!api) {
      return;
    }
    void run(`reject-${actionID}`, () => api.rejectAction(actionID, reason), (action) => setPlans((current) => replaceAction(current, action)));
  }

  function dryRunAction(actionID: string) {
    if (!api) {
      return;
    }
    void run(`dry-run-${actionID}`, () => api.dryRunAction(actionID), setActionResult);
  }

  function executeAction(actionID: string) {
    if (!api) {
      return;
    }
    void run(`execute-${actionID}`, () => api.executeAction(actionID), setActionResult);
  }

  function buildReport() {
    if (!api || !selectedIncident || !investigation) {
      return;
    }
    void run("build-report", () => api.buildReport(selectedIncident.id, investigation.id), setReport);
  }

  return {
    actionBusy,
    actionResult,
    createIncident,
    createService,
    collectEvidence,
    dryRunAction,
    error,
    executeAction,
    investigation,
    incidents,
    load,
    loadInvestigation,
    metrics,
    plans,
    proposeRemediation,
    rankHypotheses,
    report,
    buildReport,
    startWorkflowRun,
    approveAction,
    rejectAction,
    selectedIncident,
    selectedIncidentID,
    selectedService,
    selectedServiceID,
    selectIncident,
    selectService,
    services,
    startInvestigation,
    workflowEvents,
    workflowRun,
    state
  };
}

function readError(err: unknown) {
  if (err instanceof CloudPilotApiError && err.status === 404 && err.message.includes("404")) {
    return "The backend endpoint is not available yet.";
  }
  if (err instanceof Error) {
    return err.message;
  }
  return "Request failed.";
}
