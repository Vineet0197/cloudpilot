# CloudPilot

CloudPilot is a prototype autonomous cloud operations engineer. It is designed to investigate service incidents, collect operational evidence, rank likely causes, propose remediation plans, apply policy gates, and generate incident reports.

The current implementation focuses on a safe, extensible backend for demo and hackathon use. It is generic by design: service-specific behavior comes from configuration, operation packs, policies, and adapters rather than separate codebases.

## Current Status

Implemented:

- Go backend using Gin.
- Hexagonal architecture with domain, application, ports, adapters, transport, registry, and bootstrap layers.
- Incident, investigation, remediation, service profile, operation pack, and policy domain models.
- In-memory repositories for local/demo runs.
- Postgres repositories for durable users, incidents, investigations, remediation plans, and workflow progress.
- YAML-backed service catalog, operation pack registry, and policy repository.
- HTTP APIs for incidents, investigations, remediations, and reports.
- Standard API response envelope and API error mapping.
- Middleware for request ID, logging, recovery, CORS, and optional API-key authentication.
- Safe demo adapters for evidence, hypothesis ranking, remediation planning, policy evaluation, and action execution.
- Provider-neutral AI planning with Ollama and OpenAI JSON-generation adapters.
- Read-only evidence adapters for Kubernetes, Prometheus-compatible metrics, Loki-compatible logs, and local GitOps changes.
- Composite evidence collector with config-driven adapter selection.
- Docker and Railway deployment assets.
- End-to-end HTTP API flow test.

Not implemented yet:

- Real mutating remediation executors.
- Frontend/backend API integration hardening.

## Repository Layout

```text
cloudpilot/
  README.md
  ARCHITECTURE.md
  backend/
    README.md
    cmd/cloudpilot-server/
    configs/
    internal/
  frontend/
  deployments/
  docs/
```

## Backend Quick Start

```bash
cd backend
GOCACHE=/private/tmp/cloudpilot-go-cache go test ./...
go run ./cmd/cloudpilot-server
```

By default the backend reads `backend/configs/app.yaml` and starts on:

```text
http://0.0.0.0:8001
```

Health check:

```bash
curl http://localhost:8001/health
```

## Demo Flow

The backend supports this local in-memory flow:

1. Create an incident.
2. Start an investigation.
3. Collect evidence from enabled collectors.
4. Rank hypotheses.
5. Propose remediation.
6. Dry-run or approve/execute a demo action.
7. Generate an incident report.

The test [e2e_test.go](/Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot/backend/internal/transport/http/e2e_test.go:1) exercises the complete flow without calling any real external system.

## Safety Defaults

External adapters are disabled by default:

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

When enabled, the Kubernetes, observability, and GitOps adapters are read-only. The implemented action executor is a demo executor and does not mutate external systems.

## Documentation

- Backend guide: [backend/README.md](/Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot/backend/README.md:1)
- Architecture: [ARCHITECTURE.md](/Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot/ARCHITECTURE.md:1)
