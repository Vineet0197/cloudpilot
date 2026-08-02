/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package postgres

const schema = `
CREATE TABLE IF NOT EXISTS cloudpilot_users (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  api_key TEXT NOT NULL UNIQUE,
  snapshot JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cloudpilot_incidents (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  environment TEXT NOT NULL,
  severity TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  snapshot JSONB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_cloudpilot_incidents_service ON cloudpilot_incidents(service_id);
CREATE INDEX IF NOT EXISTS idx_cloudpilot_incidents_status ON cloudpilot_incidents(status);

CREATE TABLE IF NOT EXISTS cloudpilot_investigations (
  id TEXT PRIMARY KEY,
  incident_id TEXT NOT NULL,
  service_id TEXT NOT NULL,
  environment TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  snapshot JSONB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_cloudpilot_investigations_incident ON cloudpilot_investigations(incident_id);
CREATE INDEX IF NOT EXISTS idx_cloudpilot_investigations_service ON cloudpilot_investigations(service_id);
CREATE INDEX IF NOT EXISTS idx_cloudpilot_investigations_status ON cloudpilot_investigations(status);

CREATE TABLE IF NOT EXISTS cloudpilot_remediations (
  investigation_id TEXT PRIMARY KEY,
  snapshot JSONB NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cloudpilot_workflow_runs (
  id TEXT PRIMARY KEY,
  investigation_id TEXT NOT NULL,
  status TEXT NOT NULL,
  current_step TEXT NOT NULL,
  started_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  snapshot JSONB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_cloudpilot_workflow_runs_investigation ON cloudpilot_workflow_runs(investigation_id, started_at DESC);

CREATE TABLE IF NOT EXISTS cloudpilot_progress_events (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  step TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  snapshot JSONB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_cloudpilot_progress_events_run ON cloudpilot_progress_events(run_id, created_at ASC);
`
