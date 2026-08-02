import { Bell, Boxes, FileText, LogOut, RefreshCw, ShieldCheck } from "lucide-react";
import type { ReactNode } from "react";

export type OperationsView = "services" | "incidents" | "reports";

interface NavItem {
  id: OperationsView;
  label: string;
  count?: number;
}

const iconByView: Record<OperationsView, ReactNode> = {
  services: <Boxes size={17} />,
  incidents: <Bell size={17} />,
  reports: <FileText size={17} />
};

export function OperationsShell({
  actor,
  activeView,
  busy,
  children,
  error,
  navItems,
  onLogout,
  onRefresh,
  onViewChange
}: {
  actor: string;
  activeView: OperationsView;
  busy?: boolean;
  children: ReactNode;
  error?: string;
  navItems: NavItem[];
  onLogout: () => void;
  onRefresh: () => void;
  onViewChange: (view: OperationsView) => void;
}) {
  return (
    <div className="ops-shell">
      <aside className="ops-sidebar">
        <div className="brand-block">
          <div className="brand-mark"><ShieldCheck size={19} /></div>
          <div>
            <strong>CloudPilot</strong>
            <span>Operations Engineer</span>
          </div>
        </div>
        <nav className="ops-nav" aria-label="Primary">
          {navItems.map((item) => (
            <button className={activeView === item.id ? "active" : ""} key={item.id} onClick={() => onViewChange(item.id)} type="button">
              {iconByView[item.id]}
              <span>{item.label}</span>
              {item.count !== undefined ? <small>{item.count}</small> : null}
            </button>
          ))}
        </nav>
      </aside>
      <div className="ops-main">
        <header className="ops-header">
          <div>
            <h1>Service Operations</h1>
            <p>Registered services, active incidents, investigations, approvals, and reports.</p>
          </div>
          <div className="header-actions">
            {error ? <span className="header-error">{error}</span> : null}
            <span className="actor-chip">{actor}</span>
            <button className="icon-action" onClick={onRefresh} disabled={busy} aria-label="Refresh">
              <RefreshCw size={16} />
            </button>
            <button className="icon-action" onClick={onLogout} aria-label="Sign out">
              <LogOut size={16} />
            </button>
          </div>
        </header>
        {children}
      </div>
    </div>
  );
}
