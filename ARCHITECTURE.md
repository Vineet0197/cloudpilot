# CloudPilot Architecture

CloudPilot follows hexagonal architecture with a domain-driven core. The main rule is simple: business logic depends on interfaces and domain models, while infrastructure is plugged in from the outside.

## Dependency Direction

```text
Transport / Adapters / Bootstrap
        |
        v
Application Use Cases
        |
        v
Domain Models
```

Ports define the contracts between the application and the outside world:

```text
Inbound ports:  HTTP -> application use cases
Outbound ports: application use cases -> repositories, collectors, planners, evaluators, executors
```

## Runtime Flow

```text
HTTP request
  -> middleware
  -> handler
  -> DTO mapping
  -> inbound port
  -> application service
  -> domain model
  -> outbound port
  -> adapter
```

Example investigation flow:

```text
POST /api/v1/investigations/:id/evidence
  -> investigation handler
  -> CollectEvidence command
  -> application/investigation.Service
  -> service catalog + pack registry
  -> enabled EvidenceCollector adapters
  -> domain/investigation evidence
  -> investigation repository
```

## Layers

### Domain

Path:

```text
backend/internal/domain
```

Owns pure business models and invariants:

- `incident`
- `investigation`
- `remediation`
- `service`
- `pack`
- `policy`

Domain packages do not import transport, adapters, bootstrap, config, or persistence.

### Ports

Path:

```text
backend/internal/ports
```

Inbound ports describe use cases called by driving adapters:

- `IncidentUseCase`
- `InvestigationUseCase`
- `RemediationUseCase`
- `ReportUseCase`

Outbound ports describe dependencies needed by application services:

- repositories
- service catalog
- pack registry
- policy repository
- evidence collector
- hypothesis ranker
- remediation planner
- policy evaluator
- action executor
- workload/log/metric/change readers

### Application

Path:

```text
backend/internal/application
```

Owns orchestration of use cases:

- incident lifecycle
- investigation start/evidence/ranking
- remediation proposal/approval/dry-run/execution
- report generation

Application services depend on domain models and ports. They do not know about Gin, YAML, kubectl, Prometheus, Loki, or Git.

### Adapters

Path:

```text
backend/internal/adapters
```

Implemented adapters:

- `demo`: safe local/demo evidence, ranking, remediation planning, policy evaluation, and action execution.
- `persistence/memory`: in-memory repositories.
- `evidence/composite`: combines multiple evidence collectors.
- `kubernetes`: read-only Kubernetes evidence through `kubectl get`.
- `observability/prometheus`: Prometheus-compatible metric query client.
- `observability/loki`: Loki-compatible log query client.
- `observability`: provider-neutral readers and evidence collector.
- `gitops/local`: read-only local Git change reader.
- `gitops`: GitOps evidence collector.
- `ai/planning`: provider-neutral hypothesis ranking and remediation planning.
- `ai/ollama`: local open-source JSON generation through Ollama.
- `ai/openai`: OpenAI JSON generation through the Responses API.

Provider-specific code stays in provider-specific packages. Shared adapter-local types stay under adapter-local `common` packages, not global `shared`, unless they are truly cross-cutting.

### Registry

Path:

```text
backend/internal/registry
```

Loads YAML-backed configuration:

- service profiles
- operation packs
- policy sets

This makes CloudPilot generic. New services should be added through YAML profiles and packs before adding code.

### Transport

Path:

```text
backend/internal/transport/http
```

Owns HTTP concerns only:

- Gin router
- middleware
- handlers
- DTOs
- response envelope
- HTTP error rendering

Handlers call inbound ports. They do not directly call repositories or external adapters.

### Bootstrap

Path:

```text
backend/internal/bootstrap
```

Owns application startup:

- config loading
- logger construction
- dependency injection
- HTTP server lifecycle

The DI package is the composition root. It is the right place to instantiate concrete adapters and pass them into application services through ports.

### Shared

Path:

```text
backend/internal/shared
```

Small cross-cutting utilities only:

- clock
- IDs
- request context
- reusable validation helpers
- shared error categories
- API error classification

Avoid placing domain concepts here.

## Evidence Collection Design

Evidence collection is adapter-driven:

```text
application/investigation
  -> []outbound.EvidenceCollector
  -> composite collector
  -> demo / kubernetes / observability / gitops collectors
```

Adapter selection is config-driven:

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

All non-demo evidence adapters are read-only in the current implementation.

## Remediation Safety

The remediation flow separates planning, policy evaluation, approval, dry-run, and execution.

```text
Propose remediation
  -> RemediationPlanner
  -> RemediationRepository

Execute action
  -> PolicyRepository
  -> PolicyEvaluator
  -> ActionExecutor
```

The current action executor is demo-only and does not change external systems.

Future mutating executors should be added as separate adapters, gated by policy and config.

## AI Planning

CloudPilot keeps model providers behind a small adapter-local interface:

```text
application use case
  -> outbound.HypothesisRanker / outbound.RemediationPlanner
  -> adapters/ai/planning
  -> adapters/ai/common.JSONGenerator
  -> provider adapter: ollama, openai, or future provider
```

The planning adapter owns prompts, JSON schemas, and domain validation. Provider adapters only call a model endpoint and decode structured JSON. This keeps the service open for new AI providers without changing incident, investigation, remediation, or workflow code.

## SOLID Notes

- Single Responsibility: domain packages own business rules; adapters own infrastructure details; transport owns HTTP.
- Open/Closed: new evidence sources can be added by implementing `EvidenceCollector` or reader ports.
- Liskov Substitution: memory persistence, local Git, kubectl, Prometheus, and Loki implementations are replaceable through interfaces.
- Interface Segregation: outbound ports are narrow and purpose-specific.
- Dependency Inversion: application services depend on ports, not concrete adapters.

## Extension Points

Recommended future additions:

- `adapters/persistence/postgres` for durable storage.
- Additional `adapters/ai/*` providers for Anthropic, Bedrock, Azure OpenAI, or local vLLM-compatible endpoints.
- `adapters/observability/grafana` for Grafana proxy APIs, dashboards, annotations, or incident links.
- `adapters/gitops/github` for GitHub/GitLab/Argo/Flux change evidence.
- Mutating remediation executors only after policy, approval, audit, and dry-run behavior are fully implemented.
