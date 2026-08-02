# CloudPilot Low-Level Design

## Backend Package Layout

```text
backend/
  cmd/cloudpilot-server
  configs
  internal
    adapters
    application
    bootstrap
    domain
    ports
    registry
    shared
    transport/http
```

## Dependency Rule

```mermaid
flowchart TB
    Bootstrap[bootstrap/di] --> Transport[transport/http]
    Bootstrap --> Application[application]
    Bootstrap --> Adapters[adapters]
    Transport --> PortsIn[ports/inbound]
    Application --> Domain[domain]
    Application --> PortsOut[ports/outbound]
    Adapters --> PortsOut
    Adapters --> Domain
```

Domain does not import application, ports, transport, adapters, registry, or bootstrap.

## Domain Packages

```mermaid
classDiagram
    class Incident {
      ID
      Title
      Summary
      Source
      Severity
      ServiceID
      Environment
      Status
      StartInvestigation()
      AwaitApproval()
      Resolve()
      Close()
      Reopen()
    }

    class Investigation {
      ID
      IncidentID
      ServiceID
      PackIDs
      Status
      Evidence
      Hypotheses
      Start()
      AddEvidence()
      AddHypothesis()
      AwaitApproval()
      Complete()
    }

    class RemediationPlan {
      ID
      Risk
      Steps
      Rollback
      Actions
      AddAction()
      ReplaceAction()
    }

    class Action {
      ID
      Type
      Target
      ApprovalStatus
      Approve()
      Reject()
      MarkExecuted()
      MarkFailed()
    }

    Incident --> Investigation
    Investigation --> RemediationPlan
    RemediationPlan --> Action
```

## Ports

### Inbound Ports

```text
IncidentUseCase
InvestigationUseCase
RemediationUseCase
ReportUseCase
```

HTTP handlers depend on inbound ports.

### Outbound Ports

```text
IncidentRepository
InvestigationRepository
RemediationRepository
ServiceCatalog
PackRegistry
PolicyRepository
EvidenceCollector
HypothesisRanker
RemediationPlanner
PolicyEvaluator
ActionExecutor
WorkloadReader
MetricReader
LogReader
ChangeReader
```

Application services depend on outbound ports.

## Application Services

### Incident Service

Responsibilities:

- create incident
- get/list incident
- update severity
- close/reopen incident

### Investigation Service

Responsibilities:

- load incident, service profile, and packs
- start investigation
- collect evidence from enabled collectors
- rank hypotheses
- update incident/investigation lifecycle state

### Remediation Service

Responsibilities:

- propose remediation plans
- approve/reject actions
- dry-run action
- evaluate policy before execute
- execute approved action through `ActionExecutor`
- update incident/investigation/remediation state

### Report Service

Responsibilities:

- load incident/investigation/remediation state
- build Markdown or JSON incident report

## Evidence Adapter Design

```mermaid
flowchart LR
    InvestigationService[application/investigation.Service]
      --> EvidenceCollectorPort[outbound.EvidenceCollector]
      --> Composite[adapters/evidence/composite]

    Composite --> Demo[adapters/demo]
    Composite --> K8s[adapters/kubernetes]
    Composite --> Obs[adapters/observability]
    Composite --> GitOps[adapters/gitops]
```

### Kubernetes Adapter

Package:

```text
internal/adapters/kubernetes
```

Responsibilities:

- call read-only `kubectl get`
- read workloads, pods, events
- convert Kubernetes state into investigation evidence

No mutation commands are implemented.

### Observability Adapter

Packages:

```text
internal/adapters/observability
internal/adapters/observability/common
internal/adapters/observability/prometheus
internal/adapters/observability/loki
```

Responsibilities:

- `prometheus`: Prometheus-compatible HTTP query.
- `loki`: Loki-compatible HTTP query range.
- `common`: provider-neutral query result interfaces/types.
- `observability`: readers and collector that turn results into evidence.

### GitOps Adapter

Packages:

```text
internal/adapters/gitops
internal/adapters/gitops/common
internal/adapters/gitops/local
```

Responsibilities:

- `local`: read local Git history through `git log` and optional `git show --stat`.
- `common`: provider-neutral change model.
- `gitops`: evidence collector wrapper.

No remote Git operations are implemented.

## HTTP Transport Design

```mermaid
sequenceDiagram
    participant Client
    participant Middleware
    participant Handler
    participant DTO
    participant UseCase
    participant Repository

    Client->>Middleware: HTTP request
    Middleware->>Handler: request context
    Handler->>DTO: bind request
    DTO->>UseCase: command/query
    UseCase->>Repository: load/save state
    Repository-->>UseCase: domain model
    UseCase-->>Handler: result
    Handler->>DTO: response DTO
    Handler-->>Client: response envelope
```

Middleware order:

```text
Recovery -> RequestID -> CORS -> Authentication -> Logging
```

## API Error Mapping

Package:

```text
internal/shared/errors/apperror
```

Mapping:

```text
invalid command/domain validation -> 400
not found                         -> 404
policy denied                     -> 403
approval required                 -> 409
invalid state transition          -> 409
unknown                           -> 500
```

## Dependency Injection

Package:

```text
internal/bootstrap/di
```

Composition root responsibilities:

- create memory store
- load YAML registries
- select enabled evidence adapters
- construct application services
- register HTTP handlers
- build HTTP server

Adapter selection:

```mermaid
flowchart TB
    Config[config.Adapters] --> DI[bootstrap/di]
    DI -->|demo.enabled| Demo[Demo Collector]
    DI -->|kubernetes.enabled| K8s[Kubernetes Collector]
    DI -->|observability.enabled| Obs[Observability Collector]
    DI -->|gitops.enabled| GitOps[GitOps Collector]
    DI --> Composite[Composite Collector if more than one]
```

## Current Test Coverage

The backend has tests for:

- domain validation and state transitions
- inbound/outbound port contracts
- application services
- memory repositories
- registry loading
- DI composition
- HTTP middleware
- incident handler error mapping
- full HTTP E2E flow
- Kubernetes evidence adapter
- observability Prometheus/Loki clients and collector
- GitOps local reader and collector

Run:

```bash
GOCACHE=/private/tmp/cloudpilot-go-cache go test ./...
```

## Future LLD Extensions

### Postgres Persistence

Add:

```text
internal/adapters/persistence/postgres
```

Keep repository interfaces unchanged.

### LLM Adapter

Add:

```text
internal/adapters/ai/openai
```

Implement:

```text
HypothesisRanker
RemediationPlanner
```

### Grafana Adapter

Add:

```text
internal/adapters/observability/grafana
```

Use for:

- dashboard links
- annotation creation
- Explore links
- proxied Prometheus/Loki query APIs when needed

### Mutating Executors

Add only after approval/audit controls:

```text
internal/adapters/action/gitops_patch
internal/adapters/action/kubernetes
```
