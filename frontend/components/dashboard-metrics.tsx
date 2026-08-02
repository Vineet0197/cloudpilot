import { Activity, AlertTriangle, CheckCheck, Server } from "lucide-react";
import type { DashboardMetrics } from "@/lib/types";

export function DashboardMetricsStrip({ metrics }: { metrics: DashboardMetrics }) {
  const items = [
    { label: "Registered services", value: metrics.services, icon: <Server size={18} /> },
    { label: "Active incidents", value: metrics.activeIncidents, icon: <AlertTriangle size={18} /> },
    { label: "Running investigations", value: metrics.investigationsRunning, icon: <Activity size={18} /> },
    { label: "Awaiting approval", value: metrics.awaitingApproval, icon: <CheckCheck size={18} /> }
  ];

  return (
    <section className="metrics-grid">
      {items.map((item) => (
        <div className="metric-card" key={item.label}>
          <span>{item.icon}</span>
          <div>
            <strong>{item.value}</strong>
            <p>{item.label}</p>
          </div>
        </div>
      ))}
    </section>
  );
}
