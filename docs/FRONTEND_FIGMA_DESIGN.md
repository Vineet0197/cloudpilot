# CloudPilot Frontend Figma Design Brief

This document describes the recommended Figma design for the CloudPilot frontend. It is intended for a polished operational tool, not a marketing page.

## Product Experience

CloudPilot should feel like a calm operations cockpit:

- dense but readable
- fast to scan during an incident
- clear about risk and approval state
- explicit about read-only vs mutating actions
- generic across services and environments

Avoid:

- oversized hero sections
- decorative gradients
- card-heavy marketing layout
- vague AI assistant visuals
- hiding operational state behind chat only

## Primary Navigation

Desktop layout:

```text
Left sidebar
  Dashboard
  Incidents
  Investigations
  Remediations
  Reports
  Service Catalog
  Settings

Top bar
  Environment selector
  Service selector
  Adapter status
  User/API identity
```

Mobile layout:

```text
Top app bar
Bottom navigation
Main content as stacked panels
```

## Core Screens

### 1. Operations Dashboard

Purpose:

Give an operator an immediate view of active incidents and investigation health.

Layout:

```text
Header row:
  Title: Operations
  Environment selector
  New Incident button

Metric strip:
  Active Incidents
  Awaiting Approval
  Read-only Adapters Online
  Reports Generated

Main split:
  Left: Active Incident Table
  Right: Evidence Source Status

Bottom:
  Recent Investigations Timeline
```

Key components:

- severity chips
- status chips
- service/environment filters
- compact incident table
- adapter health list

### 2. Incident Detail

Purpose:

Show incident context and guide the operator through the investigation.

Layout:

```text
Header:
  Incident title
  Severity
  Status
  Service
  Environment

Left column:
  Summary
  Time window
  Source
  Current state

Right column:
  Primary actions
    Start Investigation
    Collect Evidence
    Rank Hypotheses
    Propose Remediation

Main content tabs:
  Evidence
  Hypotheses
  Remediation
  Report
```

Action button rules:

- use icon + text for primary commands
- disabled state must explain why in tooltip
- mutating action buttons must show approval/policy state

### 3. Investigation Workspace

Purpose:

Make evidence and reasoning transparent.

Layout:

```text
Top:
  Investigation status
  Current step
  Started by

Three-column body:
  Evidence list
  Hypothesis ranking
  Timeline
```

Evidence card fields:

- source
- severity
- confidence
- query
- summary
- raw reference

Hypothesis row fields:

- confidence
- statement
- supporting evidence count
- contradicting evidence count

### 4. Remediation Review

Purpose:

Let operators understand remediation risk before approval or execution.

Layout:

```text
Plan header:
  Plan title
  Risk
  Blast radius
  Requires approval

Plan body:
  Steps
  Rollback
  Actions table

Action detail:
  Type
  Target
  Dry-run result
  Policy decision
  Approval status
  Execution result
```

Risk visual language:

- Low: green accent
- Medium: amber accent
- High: red accent
- Approval required: blue/purple accent, but not dominant

### 5. Report View

Purpose:

Preview and export incident report.

Layout:

```text
Toolbar:
  Format segmented control: Markdown / JSON
  Generate
  Download

Body:
  Report preview
```

## Design Tokens

Recommended palette:

```text
Background: #F7F8FA
Surface:    #FFFFFF
Text:       #17202A
Muted:      #667085
Border:     #D0D5DD
Primary:    #2563EB
Success:    #16A34A
Warning:    #D97706
Danger:     #DC2626
Info:       #0891B2
```

Use a neutral operational palette with restrained color. Color should communicate state, not decorate the page.

Typography:

```text
Font: Inter or system UI
Page title: 24-28px
Section title: 16-18px
Body: 14px
Table text: 13-14px
Caption: 12px
```

Spacing:

```text
4px base grid
8px compact gaps
16px section gaps
24px page gutters
```

Radius:

```text
Cards: 8px max
Buttons: 6px
Inputs: 6px
Chips: 999px
```

## Component Inventory

Create these Figma components:

- App shell
- Sidebar item
- Top bar
- Environment selector
- Service selector
- Incident table
- Status chip
- Severity chip
- Risk chip
- Adapter status row
- Evidence card
- Hypothesis row
- Timeline event
- Remediation plan panel
- Action table
- Policy decision banner
- Report preview
- Empty state
- Error state
- Loading skeleton

## Figma Pages

Recommended Figma file pages:

```text
00 Cover
01 Design Tokens
02 Components
03 Desktop Flows
04 Mobile Flows
05 Prototype
06 Handoff Notes
```

## Prototype Flow

Prototype this click path:

```text
Dashboard
  -> Open active incident
  -> Start investigation
  -> Collect evidence
  -> Rank hypotheses
  -> Propose remediation
  -> Dry run
  -> Approve action
  -> Execute demo action
  -> Generate report
```

## API Mapping

Map UI actions to backend APIs:

```text
New Incident              POST /api/v1/incidents
Open Incident             GET /api/v1/incidents/:id
Start Investigation       POST /api/v1/investigations
Collect Evidence          POST /api/v1/investigations/:id/evidence
Rank Hypotheses           POST /api/v1/investigations/:id/hypotheses/rank
Propose Remediation       POST /api/v1/investigations/:id/remediations
Approve Action            POST /api/v1/remediation-actions/:id/approve
Dry Run Action            POST /api/v1/remediation-actions/:id/dry-run
Execute Action            POST /api/v1/remediation-actions/:id/execute
Generate Report           GET /api/v1/reports/incident
```

## Handoff Notes

Frontend implementation should prioritize:

- real operational screens first
- no marketing landing page as the first screen
- stable layouts for tables, timelines, and action panels
- explicit loading, empty, and error states
- clear read-only badges for external adapters
- clear approval state before any execute action
