"use client";

import { FormEvent, useState } from "react";
import { AlertCircle, Plus } from "lucide-react";
import type { CreateIncidentInput, Incident, ServiceProfile, Severity } from "@/lib/types";
import { SeverityChip, StateChip } from "./status-chip";

const severities: Severity[] = ["SEV1", "SEV2", "SEV3", "SEV4"];

export function IncidentWorkbench({
  busy,
  incidents,
  selectedIncidentID,
  service,
  onCreate,
  onSelect
}: {
  busy?: boolean;
  incidents: Incident[];
  selectedIncidentID?: string;
  service?: ServiceProfile;
  onCreate: (input: CreateIncidentInput) => void;
  onSelect: (incidentID: string) => void;
}) {
  const [title, setTitle] = useState("");
  const [summary, setSummary] = useState("");
  const [severity, setSeverity] = useState<Severity>("SEV2");
  const [timeWindow, setTimeWindow] = useState("last_30m");

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!service) {
      return;
    }
    onCreate({
      title: title.trim(),
      summary: summary.trim(),
      source: "operator",
      severity,
      service_id: service.id,
      environment: service.environment,
      time_window: timeWindow.trim()
    });
    setTitle("");
    setSummary("");
  }

  return (
    <section className="panel incident-panel">
      <div className="panel-heading">
        <div>
          <h2>Incidents</h2>
          <p>{service ? `${service.name} · ${service.environment}` : "Select a service to view incidents."}</p>
        </div>
        <AlertCircle size={18} />
      </div>
      <form className="incident-form" onSubmit={submit}>
        <input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Incident title" disabled={!service || busy} />
        <select value={severity} onChange={(event) => setSeverity(event.target.value as Severity)} disabled={!service || busy}>
          {severities.map((item) => <option key={item}>{item}</option>)}
        </select>
        <input value={timeWindow} onChange={(event) => setTimeWindow(event.target.value)} placeholder="Time window" disabled={!service || busy} />
        <textarea value={summary} onChange={(event) => setSummary(event.target.value)} placeholder="What changed or what is impacted?" disabled={!service || busy} rows={3} />
        <button className="primary-action" type="submit" disabled={!service || busy || !title.trim() || !summary.trim() || !timeWindow.trim()}>
          <Plus size={16} />
          Create incident
        </button>
      </form>
      <div className="incident-list">
        {service && incidents.length === 0 ? <div className="empty-state">No incidents returned for this service.</div> : null}
        {incidents.map((incident) => (
          <button className={`incident-row ${incident.id === selectedIncidentID ? "selected" : ""}`} key={incident.id} onClick={() => onSelect(incident.id)}>
            <div>
              <strong>{incident.title}</strong>
              <span>{incident.id} · {incident.time_window}</span>
            </div>
            <div className="chip-row">
              <SeverityChip severity={incident.severity} />
              <StateChip state={incident.status} />
            </div>
          </button>
        ))}
      </div>
    </section>
  );
}
