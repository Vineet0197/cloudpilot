"use client";

import { Check, FileTerminal, PlayCircle, ShieldAlert, X } from "lucide-react";
import { useState } from "react";
import type { ActionResult, RemediationPlan } from "@/lib/types";
import { IconButton } from "./icon-button";
import { RiskChip, StateChip } from "./status-chip";

export function RemediationQueue({
  actionResult,
  busy,
  plans,
  onApprove,
  onDeny,
  onDryRun,
  onExecute
}: {
  actionResult?: ActionResult;
  busy?: boolean;
  plans: RemediationPlan[];
  onApprove: (actionID: string) => void;
  onDeny: (actionID: string, reason: string) => void;
  onDryRun: (actionID: string) => void;
  onExecute: (actionID: string) => void;
}) {
  const [denyReason, setDenyReason] = useState("Rejected by operator review.");
  const safePlans = Array.isArray(plans) ? plans : [];

  return (
    <section className="panel remediation-panel">
      <div className="panel-heading">
        <div>
          <h2>Remediation Review</h2>
          <p>Human approval, dry-run output, and execution state for proposed actions.</p>
        </div>
        <ShieldAlert size={18} />
      </div>
      {safePlans.length === 0 ? <div className="empty-state">No remediation plans have been proposed for the selected investigation.</div> : null}
      <div className="remediation-list">
        {safePlans.map((plan) => (
          <article className="remediation-card" key={plan.id}>
            <div className="remediation-title">
              <div>
                <h3>{plan.title}</h3>
                <p>{plan.blast_radius}</p>
              </div>
              <RiskChip risk={plan.risk} />
            </div>
            <ol>
              {(Array.isArray(plan.steps) ? plan.steps : []).map((step) => <li key={step}>{step}</li>)}
            </ol>
            <div className="rollback-box"><strong>Rollback</strong><span>{plan.rollback}</span></div>
            {(Array.isArray(plan.actions) ? plan.actions : []).map((action) => (
              <div className="approval-row" key={action.id}>
                <div>
                  <strong>{action.type}</strong>
                  <span>{action.target}</span>
                </div>
                <StateChip state={action.approval_status} />
                <div className="row-actions">
                  <IconButton icon={<FileTerminal size={15} />} onClick={() => onDryRun(action.id)} disabled={busy}>Dry-run</IconButton>
                  <IconButton icon={<X size={15} />} onClick={() => onDeny(action.id, denyReason)} disabled={busy || action.approval_status !== "pending"}>Deny</IconButton>
                  <IconButton icon={<Check size={15} />} onClick={() => onApprove(action.id)} disabled={busy || action.approval_status !== "pending"}>Approve</IconButton>
                  <IconButton icon={<PlayCircle size={15} />} onClick={() => onExecute(action.id)} disabled={busy || action.approval_status !== "approved"} variant="primary">Execute</IconButton>
                </div>
              </div>
            ))}
          </article>
        ))}
      </div>
      {safePlans.length > 0 ? (
        <label className="deny-reason">
          <span>Deny reason</span>
          <input value={denyReason} onChange={(event) => setDenyReason(event.target.value)} disabled={busy} />
        </label>
      ) : null}
      {actionResult ? <div className="result-banner">{actionResult.message || actionResult.status}</div> : null}
    </section>
  );
}
