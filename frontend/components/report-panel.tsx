"use client";

import { Download, FileText } from "lucide-react";
import type { Incident, IncidentReport, Investigation } from "@/lib/types";
import { IconButton } from "./icon-button";

export function ReportPanel({ busy, incident, investigation, report, onGenerate }: { busy?: boolean; incident?: Incident; investigation?: Investigation; report?: IncidentReport; onGenerate: () => void }) {
  const canGenerate = Boolean(incident?.id && investigation?.id);
  const readiness = !incident?.id
    ? "Select an incident to prepare a report."
    : !investigation?.id && busy
      ? "Loading investigation context for the selected incident."
      : !investigation?.id
        ? "Start or open the investigation before generating a report."
        : "Investigation context is available. Generate the report when ready.";

  function download() {
    if (!report?.content) {
      return;
    }
    const blob = new Blob([report.content], { type: report.content_type || "text/plain" });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = report.file_name || "cloudpilot-report.md";
    anchor.click();
    URL.revokeObjectURL(url);
  }

  return (
    <section className="panel report-panel">
      <div className="panel-heading">
        <div>
          <h2>Incident Report</h2>
          <p>{report?.file_name ?? readiness}</p>
        </div>
        <FileText size={18} />
      </div>
      <div className="report-actions">
        <IconButton icon={<FileText size={15} />} onClick={onGenerate} disabled={busy || !canGenerate}>Generate</IconButton>
        <IconButton icon={<Download size={15} />} onClick={download} disabled={!report?.content}>Download</IconButton>
      </div>
      {report?.content ? <pre className="report-preview">{report.content}</pre> : <div className="empty-state">{readiness}</div>}
    </section>
  );
}
