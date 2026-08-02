# CloudPilot Deployments

This folder contains deployment assets for running CloudPilot with durable persistence.

## Local Reviewer Stack

Run Postgres, backend, and frontend locally:

```bash
cd /Users/vineetaggarwal/Workspace/Personal/Workspace/cloudpilot
docker compose -f deployments/docker-compose.local.yml up --build
```

URLs:

```text
Frontend: http://localhost:3000
Backend:  http://localhost:8001
Postgres: localhost:5432
```

The compose file uses Postgres persistence:

```text
CLOUDPILOT_PERSISTENCE_PROVIDER=postgres
DATABASE_URL=postgres://cloudpilot:cloudpilot@postgres:5432/cloudpilot?sslmode=disable
```

For local open-source AI, run Ollama on the host before starting a workflow:

```bash
ollama serve
ollama pull llama3.1:8b
```

The backend container calls Ollama through:

```text
CLOUDPILOT_OLLAMA_BASEURL=http://host.docker.internal:11434
```

## Railway

Recommended Railway setup:

1. Create a Railway project.
2. Add a managed Postgres service.
3. Add a backend service from this repository using `backend/Dockerfile`.
4. Add a frontend service from this repository using `frontend/Dockerfile`.
5. Configure backend variables from [backend.env.example](railway/backend.env.example).
6. Configure frontend variables from [frontend.env.example](railway/frontend.env.example).

Backend must have:

```text
CLOUDPILOT_PERSISTENCE_PROVIDER=postgres
DATABASE_URL=${{Postgres.DATABASE_URL}}
CLOUDPILOT_HTTP_AUTH_ENABLED=true
```

Railway injects `PORT`; the backend maps that into `CLOUDPILOT_HTTP_PORT` automatically through config binding.

Frontend must have:

```text
NEXT_PUBLIC_CLOUDPILOT_API_URL=https://your-backend-service-url
```

Because this is a `NEXT_PUBLIC_*` value, set it before Railway builds the frontend service. The value is embedded into the browser bundle.

## AI Runtime

Postgres persistence is independent from AI. For hackathon judging you have three choices:

- Local demo: use Docker Compose plus local Ollama. This keeps model inference on your laptop.
- Cloud demo with OSS AI: deploy an Ollama-compatible runtime separately and set `CLOUDPILOT_OLLAMA_BASEURL` to that HTTPS URL.
- Cloud demo without AI: set `CLOUDPILOT_FEATURES_AIENABLED=false` and `CLOUDPILOT_ADAPTERS_DEMO_ENABLED=true`.

Do not send private company incident data to a third-party model provider unless the deployment and data handling have been approved internally.

## Persistence Design

The backend selects persistence through configuration:

```text
CLOUDPILOT_PERSISTENCE_PROVIDER=memory
CLOUDPILOT_PERSISTENCE_PROVIDER=postgres
```

Postgres tables are created automatically on backend startup. The adapter stores each aggregate snapshot as JSONB and also maintains indexed columns for common filters such as service, environment, status, and investigation ID.
