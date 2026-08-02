# CloudPilot Backend

The CloudPilot backend is a Go service that implements the core incident investigation and remediation workflow using hexagonal architecture.

## Requirements

- Go `1.26.3` or compatible with the module version in `go.mod`.
- Optional: `kubectl` if the Kubernetes evidence adapter is enabled.
- Optional: Prometheus-compatible endpoint if the metrics adapter is enabled.
- Optional: Loki-compatible endpoint if the logs adapter is enabled.
- Optional: local Git repository path if the GitOps adapter is enabled.
- Optional: Ollama for local open-source AI planning, or `OPENAI_API_KEY` when using the OpenAI provider.

## Run

```bash
cd /Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot/backend
go run ./cmd/cloudpilot-server
```

Default address from `configs/app.yaml`:

```text
http://localhost:8001
```

Health check:

```bash
curl http://localhost:8001/health
```

## Test

In this Codex environment, use a writable Go cache:

```bash
cd /Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot/backend
GOCACHE=/private/tmp/cloudpilot-go-cache go test ./...
```

## Configuration

Main config:

```text
configs/app.yaml
```

Registry config:

```text
configs/services/
configs/packs/
configs/policies/
```

Persistence selection:

```yaml
persistence:
  provider: memory

database:
  url: ""
  host: localhost
  port: 5432
  user: postgres
  password: ""
  name: cloudpilot
  sslmode: disable
```

For Railway or another managed Postgres provider, prefer `DATABASE_URL`:

```bash
CLOUDPILOT_PERSISTENCE_PROVIDER=postgres
DATABASE_URL="postgres://..."
```

Postgres schema migration runs automatically at startup.

Safe defaults:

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

External adapters are read-only and disabled by default.

AI hypothesis and remediation planning:

```yaml
features:
  aiEnabled: true

ai:
  provider: ollama

ollama:
  baseURL: http://localhost:11434
  model: llama3.1:8b
  timeoutSeconds: 90
  maxOutputTokens: 2200

openai:
  baseURL: https://api.openai.com/v1
  model: gpt-5
  timeoutSeconds: 45
  maxOutputTokens: 2200
```

CloudPilot uses a provider-neutral AI planning adapter. `ai.provider=ollama` runs against a local open-source model through Ollama. `ai.provider=openai` uses OpenAI and requires the key through environment, not YAML:

```bash
export OPENAI_API_KEY="..."
```

For the hackathon local AI path:

```bash
ollama serve
ollama pull llama3.1:8b

cd /Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot/backend
CLOUDPILOT_AI_PROVIDER=ollama \
CLOUDPILOT_OLLAMA_MODEL=llama3.1:8b \
CLOUDPILOT_HTTP_AUTH_ENABLED=true \
CLOUDPILOT_ADAPTERS_DEMO_ENABLED=false \
CLOUDPILOT_ADAPTERS_KUBERNETES_ENABLED=true \
go run ./cmd/cloudpilot-server
```

The local demo ranker/planner are only used when `features.aiEnabled=false` and `adapters.demo.enabled=true`.

## API Routes

Health:

```text
GET /health
```

Incidents:

```text
POST  /api/v1/incidents
GET   /api/v1/incidents
GET   /api/v1/incidents/:id
PATCH /api/v1/incidents/:id/severity
POST  /api/v1/incidents/:id/close
POST  /api/v1/incidents/:id/reopen
```

Investigations:

```text
POST /api/v1/investigations
GET  /api/v1/investigations
GET  /api/v1/investigations/:id
GET  /api/v1/incident-investigations/:incident_id
POST /api/v1/investigations/:id/evidence
POST /api/v1/investigations/:id/hypotheses/rank
POST /api/v1/investigations/:id/run
GET  /api/v1/investigations/:id/run
GET  /api/v1/investigations/:id/events
```

Remediation:

```text
GET  /api/v1/investigations/:id/remediations
POST /api/v1/investigations/:id/remediations
POST /api/v1/remediation-actions/:id/approve
POST /api/v1/remediation-actions/:id/reject
POST /api/v1/remediation-actions/:id/dry-run
POST /api/v1/remediation-actions/:id/execute
```

Reports:

```text
GET /api/v1/reports/incident
```

## Example Flow

Create incident:

```bash
curl -s http://localhost:8001/api/v1/incidents \
  -H 'Content-Type: application/json' \
  -d '{
    "id": "inc-demo",
    "title": "Checkout API errors",
    "summary": "Error rate increased after a rollout.",
    "source": "demo",
    "severity": "SEV2",
    "service_id": "checkout-api",
    "environment": "demo-us",
    "time_window": "last_30m"
  }'
```

Start investigation:

```bash
curl -s http://localhost:8001/api/v1/investigations \
  -H 'Content-Type: application/json' \
  -d '{
    "id": "inv-demo",
    "incident_id": "inc-demo",
    "started_by": "operator"
  }'
```

Collect evidence:

```bash
curl -s http://localhost:8001/api/v1/investigations/inv-demo/evidence \
  -H 'Content-Type: application/json' \
  -d '{"actor": "operator"}'
```

Rank hypotheses:

```bash
curl -s http://localhost:8001/api/v1/investigations/inv-demo/hypotheses/rank \
  -H 'Content-Type: application/json' \
  -d '{"actor": "operator"}'
```

Propose remediation:

```bash
curl -s http://localhost:8001/api/v1/investigations/inv-demo/remediations \
  -H 'Content-Type: application/json' \
  -d '{"actor": "operator"}'
```

Generate report:

```bash
curl -s 'http://localhost:8001/api/v1/reports/incident?incident_id=inc-demo&actor=operator&format=markdown'
```

## Backend Structure

```text
cmd/cloudpilot-server      Server entrypoint
configs                    App config, services, packs, policies
internal/bootstrap         Config, logger, DI, lifecycle
internal/domain            Pure business model
internal/ports             Inbound and outbound interfaces
internal/application       Use case orchestration
internal/adapters          External implementations
internal/registry          YAML registry loaders
internal/transport/http    HTTP router, middleware, DTOs, handlers
internal/shared            Small cross-cutting utilities
```

## Adapter Notes

Kubernetes:

```yaml
adapters:
  kubernetes:
    enabled: true

kubernetes:
  kubectlBinary: kubectl
  kubeConfigPath: ~/.kube/config
  context: ""
  namespace: default
```

Observability:

```yaml
adapters:
  observability:
    enabled: true

observability:
  metrics:
    baseURL: http://prometheus:9090
  logs:
    baseURL: http://loki:3100
    limit: 100
```

GitOps:

```yaml
adapters:
  gitops:
    enabled: true

gitops:
  repoPath: /path/to/gitops/repo
  lookback: 24h
  pathHints:
    - k8s
    - manifests
    - helm
    - charts
    - deploy
  maxCommits: 20
  gitBinary: git
  includeDiffStat: true
```

## Error Responses

All HTTP handlers use a common envelope:

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "invalid incident command: actor is required"
  }
}
```

Common mappings:

- `400`: invalid commands or domain validation errors
- `403`: policy denied
- `404`: not found
- `409`: invalid state transition or approval required
- `500`: unexpected server error
