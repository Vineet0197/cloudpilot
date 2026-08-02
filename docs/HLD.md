# CloudPilot High-Level Design

## Purpose

CloudPilot is an autonomous cloud operations engineer for service operations. It helps operators investigate incidents, collect read-only evidence, rank hypotheses, propose remediation plans, enforce policy gates, and generate reports.

The current design is intentionally generic. Service-specific behavior is configured through service profiles, operation packs, policies, and adapters.

## Goals

- Provide a safe local/demo operations assistant for hackathon use.
- Support any configured service, not a hardcoded service architecture.
- Keep investigation read-only by default.
- Keep remediation execution policy-gated and demo-only until production controls exist.
- Make future integration with Kubernetes tools such as Lens straightforward.

## Non-Goals

- Replace observability platforms.
- Execute production mutations without policy, approval, audit, and dry-run controls.
- Encode private service architecture in public code or docs.
- Build separate codebases per service.

## System Context

```mermaid
flowchart LR
    Operator[Operator / SRE] --> UI[CloudPilot Frontend]
    UI --> API[CloudPilot Backend API]
    API --> Config[YAML Service Profiles / Packs / Policies]
    API --> K8s[Kubernetes Read Adapter]
    API --> Metrics[Prometheus Metrics]
    API --> Logs[Loki Logs]
    API --> Git[Local GitOps Repository]
    API --> Report[Incident Report]

    subgraph Safe_Defaults[Safety Defaults]
      Demo[Demo Adapters Enabled]
      ReadOnly[External Adapters Read Only]
      Policy[Policy Gates]
    end

    API --> Safe_Defaults
```

## Major Capabilities

### Incident Management

CloudPilot tracks incidents with:

- title
- summary
- source
- severity
- service ID
- environment
- time window
- status

### Investigation

An investigation starts from an incident and uses service profile plus operation packs to decide what evidence to collect.

Evidence sources can include:

- demo fixtures
- Kubernetes workload/pod/event state
- Prometheus-compatible metrics
- Loki-compatible logs
- local GitOps changes

### Hypothesis Ranking

The current demo ranker produces deterministic hypotheses based on collected evidence. Future rankers can be LLM-backed or rules-backed behind the same outbound port.

### Remediation

Remediation has explicit stages:

```mermaid
flowchart LR
    Propose[Propose Plan] --> Policy[Evaluate Policy]
    Policy -->|Allow| AutoApprove[Auto Approve]
    Policy -->|Requires Approval| Approval[Human Approval]
    Policy -->|Deny| Stop[Stop]
    AutoApprove --> DryRun[Dry Run]
    Approval --> DryRun
    DryRun --> Execute[Execute]
    Execute --> Report[Report Result]
```

The current executor is demo-only and does not mutate external systems.

## High-Level Architecture

```mermaid
flowchart TB
    subgraph Transport[Transport Layer]
      HTTP[HTTP Router]
      Middleware[Middleware]
      Handlers[Handlers]
      DTO[DTO Mapping]
    end

    subgraph Application[Application Layer]
      IncidentUC[Incident Use Case]
      InvestigationUC[Investigation Use Case]
      RemediationUC[Remediation Use Case]
      ReportUC[Report Use Case]
    end

    subgraph Domain[Domain Layer]
      Incident[Incident]
      Investigation[Investigation]
      Remediation[Remediation]
      Service[Service Profile]
      Pack[Operation Pack]
      Policy[Policy]
    end

    subgraph Ports[Ports]
      Inbound[Inbound Ports]
      Outbound[Outbound Ports]
    end

    subgraph Adapters[Adapters]
      Memory[Memory Persistence]
      Registry[YAML Registry]
      Demo[Demo Adapters]
      Kubernetes[Kubernetes Read]
      Observability[Prometheus / Loki Read]
      GitOps[Local GitOps Read]
    end

    HTTP --> Middleware --> Handlers --> DTO --> Inbound
    Inbound --> Application
    Application --> Domain
    Application --> Outbound
    Outbound --> Adapters
```

## Data and Configuration Model

CloudPilot is configured through YAML registries:

```text
backend/configs/services/
backend/configs/packs/
backend/configs/policies/
```

### Service Profile

A service profile identifies a service operationally:

- service ID
- environment
- namespace
- selectors
- pack IDs
- signals
- metadata

### Operation Pack

An operation pack describes reusable investigation/remediation capabilities:

- symptoms
- required tools
- capabilities
- workflow steps
- public safety flag

### Policy

Policy rules decide whether an action is:

- allowed
- denied
- approval-gated

## Deployment View

```mermaid
flowchart LR
    Browser[Browser / Lens Future Integration] --> Backend[CloudPilot Backend Container]
    Backend --> Config[Mounted / Bundled Configs]
    Backend --> Memory[In-Memory Store]
    Backend -. optional read-only .-> KubeAPI[Kubernetes via kubectl]
    Backend -. optional read-only .-> Prom[Prometheus]
    Backend -. optional read-only .-> Loki[Loki]
    Backend -. optional read-only .-> GitRepo[Local Git Repo]
```

## Safety Model

Default config:

```yaml
adapters:
  demo:
    enabled: true
  kubernetes:
    enabled: false
  observability:
    enabled: false
  gitops:
    enabled: false
```

Safety principles:

- Read-only adapters are disabled by default.
- Mutating execution is demo-only today.
- Policy evaluation runs before execute.
- Approval is required for configured environments/actions.
- Service-specific knowledge stays in private/internal configs, not code.

## Future Roadmap

- Durable persistence through Postgres.
- Grafana adapter for dashboard links, annotations, and proxy APIs.
- LLM-backed ranker and remediation planner.
- GitHub/GitLab/Argo/Flux change readers.
- Real mutating executors with approval, audit, and rollback controls.
- Lens plugin or embedded panel integration.
