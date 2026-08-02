import { Activity, Bot, CheckCircle2, CircleDashed, FileSearch, Play, RotateCw, Search, Workflow, XCircle } from "lucide-react";
import type { Incident, Investigation, RemediationPlan, WorkflowEvent, WorkflowRun } from "@/lib/types";
import { IconButton } from "./icon-button";
import { StateChip } from "./status-chip";

export function InvestigationWorkbench({
  busy,
  incident,
  investigation,
  plans,
  onCollectEvidence,
  onLoadInvestigation,
  onProposeRemediation,
  onRankHypotheses,
  onStartInvestigation,
  onStartWorkflowRun,
  workflowEvents,
  workflowRun
}: {
  busy?: boolean;
  incident?: Incident;
  investigation?: Investigation;
  plans: RemediationPlan[];
  workflowEvents: WorkflowEvent[];
  workflowRun?: WorkflowRun;
  onCollectEvidence: () => void;
  onLoadInvestigation: () => void;
  onProposeRemediation: () => void;
  onRankHypotheses: () => void;
  onStartInvestigation: () => void;
  onStartWorkflowRun: () => void;
}) {
  const evidence = Array.isArray(investigation?.evidence) ? investigation.evidence : [];
  const hypotheses = Array.isArray(investigation?.hypotheses) ? investigation.hypotheses : [];
  const safePlans = Array.isArray(plans) ? plans : [];
  const hasInvestigation = Boolean(investigation?.id);
  const hasEvidence = evidence.length > 0;
  const hasHypotheses = hypotheses.length > 0;
  const currentStep = investigation?.current_step?.replaceAll("_", " ") ?? "not started";

  return (
    <section className="panel investigation-panel">
      <div className="panel-heading">
        <div>
          <h2>Investigation</h2>
          <p>{incident ? `${incident.summary} Current step: ${currentStep}.` : "Select an incident to inspect or start an investigation."}</p>
        </div>
        {investigation ? <StateChip state={investigation.status} /> : <FileSearch size={18} />}
      </div>
      <div className="action-grid">
        <IconButton icon={<Bot size={16} />} onClick={onStartWorkflowRun} disabled={!incident || busy || workflowRun?.status === "running"} variant="primary">
          Run
        </IconButton>
        <IconButton icon={<Play size={16} />} onClick={onStartInvestigation} disabled={!incident || busy}>
          Start
        </IconButton>
        <IconButton icon={<Search size={16} />} onClick={onLoadInvestigation} disabled={!incident || busy}>
          Open
        </IconButton>
        <IconButton icon={<Activity size={16} />} onClick={onCollectEvidence} disabled={!hasInvestigation || busy}>
          Evidence
        </IconButton>
        <IconButton icon={<RotateCw size={16} />} onClick={onRankHypotheses} disabled={!hasEvidence || busy}>
          Rank
        </IconButton>
        <IconButton icon={<Workflow size={16} />} onClick={onProposeRemediation} disabled={!hasHypotheses || busy} variant="primary">
          Remediation
        </IconButton>
      </div>
      <WorkflowProgress run={workflowRun} events={workflowEvents} />
      <div className="three-column">
        <SignalList title="Evidence" count={evidence.length} items={evidence.map((item) => item.summary ?? item.query ?? "Evidence returned without summary")} />
        <SignalList title="Hypotheses" count={hypotheses.length} items={hypotheses.map((item) => item.statement ?? "Hypothesis returned without statement")} />
        <SignalList title="Plans" count={safePlans.length} items={safePlans.map((plan) => plan.title)} />
      </div>
    </section>
  );
}

function WorkflowProgress({ events, run }: { events: WorkflowEvent[]; run?: WorkflowRun }) {
  const safeEvents = Array.isArray(events) ? events : [];
  if (!run && safeEvents.length === 0) {
    return null;
  }
  return (
    <div className="workflow-progress">
      <div className="workflow-progress-header">
        <div>
          <strong>Automation timeline</strong>
          <span>{run ? `${run.status.replaceAll("_", " ")} · ${run.current_step.replaceAll("_", " ")}` : "waiting"}</span>
        </div>
        {run?.status ? <StateChip state={run.status} /> : null}
      </div>
      <div className="workflow-events">
        {safeEvents.slice(-6).map((event) => (
          <div className={`workflow-event ${event.status}`} key={event.id}>
            {eventIcon(event.status)}
            <div>
              <strong>{event.message}</strong>
              <span>{event.step.replaceAll("_", " ")} · attempt {event.attempt}</span>
              {event.detail ? <p>{event.detail}</p> : null}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

function eventIcon(status: WorkflowEvent["status"]) {
  if (status === "failed") {
    return <XCircle size={16} />;
  }
  if (status === "completed") {
    return <CheckCircle2 size={16} />;
  }
  return <CircleDashed size={16} />;
}

function SignalList({ count, items, title }: { count: number; items: string[]; title: string }) {
  return (
    <div className="signal-column">
      <div>
        <strong>{title}</strong>
        <span>{count}</span>
      </div>
      {items.length === 0 ? <p>No records yet.</p> : null}
      {items.slice(0, 4).map((item, index) => <p key={`${title}-${index}`}>{item}</p>)}
    </div>
  );
}
