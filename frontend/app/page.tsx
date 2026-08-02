"use client";

import { useEffect, useMemo, useState } from "react";
import { DashboardMetricsStrip } from "@/components/dashboard-metrics";
import { IncidentWorkbench } from "@/components/incident-workbench";
import { InvestigationWorkbench } from "@/components/investigation-workbench";
import { LoginPanel } from "@/components/login-panel";
import { OperationsShell, type OperationsView } from "@/components/operations-shell";
import { RemediationQueue } from "@/components/remediation-queue";
import { ReportPanel } from "@/components/report-panel";
import { ServiceList } from "@/components/service-list";
import { useOperationsDashboard } from "@/hooks/use-operations-dashboard";
import { useSession } from "@/hooks/use-session";

export default function Home() {
  const auth = useSession();
  const dashboard = useOperationsDashboard(auth.session);
  const [activeView, setActiveView] = useState<OperationsView>("services");
  const [reportContextAttemptedFor, setReportContextAttemptedFor] = useState<string>();
  const busy = Boolean(dashboard.actionBusy) || dashboard.state === "loading";
  const pendingReports = dashboard.report?.content ? 1 : 0;
  const navItems = useMemo(() => [
    { id: "services" as const, label: "Services", count: dashboard.services.length },
    { id: "incidents" as const, label: "Incidents", count: dashboard.incidents.length },
    { id: "reports" as const, label: "Reports", count: pendingReports }
  ], [dashboard.incidents.length, dashboard.services.length, pendingReports]);

  useEffect(() => {
    if (activeView !== "reports" || !dashboard.selectedIncidentID || dashboard.investigation?.id) {
      return;
    }
    if (reportContextAttemptedFor === dashboard.selectedIncidentID) {
      return;
    }
    setReportContextAttemptedFor(dashboard.selectedIncidentID);
    dashboard.loadInvestigation();
  }, [activeView, dashboard, reportContextAttemptedFor]);

  if (!auth.ready) {
    return <main className="login-page"><div className="empty-state">Loading session...</div></main>;
  }

  if (!auth.authenticated || !auth.session) {
    return <LoginPanel onAuthenticated={auth.completeAuth} />;
  }

  return (
    <OperationsShell
      actor={auth.session.actor}
      activeView={activeView}
      busy={busy}
      error={dashboard.error}
      navItems={navItems}
      onLogout={auth.logout}
      onRefresh={dashboard.load}
      onViewChange={setActiveView}
    >
      <DashboardMetricsStrip metrics={dashboard.metrics} />
      {activeView === "services" ? (
        <div className="workspace-grid">
          <ServiceList busy={busy} services={dashboard.services} state={dashboard.state} selectedServiceID={dashboard.selectedServiceID} onCreate={dashboard.createService} onSelect={dashboard.selectService} />
          <IncidentWorkbench
            busy={busy}
            incidents={dashboard.incidents}
            selectedIncidentID={dashboard.selectedIncidentID}
            service={dashboard.selectedService}
            onCreate={dashboard.createIncident}
            onSelect={(incidentID) => {
              dashboard.selectIncident(incidentID);
              setActiveView("incidents");
            }}
          />
        </div>
      ) : null}
      {activeView === "incidents" ? (
        <>
          <div className="workspace-grid">
            <IncidentWorkbench
              busy={busy}
              incidents={dashboard.incidents}
              selectedIncidentID={dashboard.selectedIncidentID}
              service={dashboard.selectedService}
              onCreate={dashboard.createIncident}
              onSelect={dashboard.selectIncident}
            />
            <InvestigationWorkbench
              busy={busy}
              incident={dashboard.selectedIncident}
              investigation={dashboard.investigation}
              plans={dashboard.plans}
              onStartInvestigation={dashboard.startInvestigation}
              onLoadInvestigation={dashboard.loadInvestigation}
              onCollectEvidence={dashboard.collectEvidence}
              onRankHypotheses={dashboard.rankHypotheses}
              onProposeRemediation={dashboard.proposeRemediation}
              onStartWorkflowRun={dashboard.startWorkflowRun}
              workflowEvents={dashboard.workflowEvents}
              workflowRun={dashboard.workflowRun}
            />
          </div>
          <RemediationQueue
            actionResult={dashboard.actionResult}
            busy={busy}
            plans={dashboard.plans}
            onApprove={dashboard.approveAction}
            onDeny={dashboard.rejectAction}
            onDryRun={dashboard.dryRunAction}
            onExecute={dashboard.executeAction}
          />
        </>
      ) : null}
      {activeView === "reports" ? (
        <div className="workspace-grid lower">
          <IncidentWorkbench
            busy={busy}
            incidents={dashboard.incidents}
            selectedIncidentID={dashboard.selectedIncidentID}
            service={dashboard.selectedService}
            onCreate={dashboard.createIncident}
            onSelect={(incidentID) => {
              setReportContextAttemptedFor(undefined);
              dashboard.selectIncident(incidentID);
            }}
          />
          <ReportPanel busy={busy} incident={dashboard.selectedIncident} investigation={dashboard.investigation} report={dashboard.report} onGenerate={dashboard.buildReport} />
        </div>
      ) : null}
    </OperationsShell>
  );
}
