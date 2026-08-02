# CloudPilot Diagrams

GitHub renders the Mermaid diagrams in this file directly. Editable draw.io sources are also available in the same directory.

## System Context

```mermaid
flowchart LR
    Operator[Operator / SRE] --> Frontend[CloudPilot Frontend]
    Frontend --> Backend[CloudPilot Backend API]
    Backend --> Config[YAML Registries]
    Backend --> Demo[Demo Adapters]
    Backend -. read-only .-> Kubernetes[Kubernetes]
    Backend -. read-only .-> Prometheus[Prometheus]
    Backend -. read-only .-> Loki[Loki]
    Backend -. read-only .-> GitRepo[Local GitOps Repo]
    Backend --> Report[Incident Report]
```

Editable source:

- [system-context.drawio](./system-context.drawio)

## Backend Hexagonal Architecture

```mermaid
flowchart TB
    subgraph Transport
      Router[Router]
      Middleware[Middleware]
      Handlers[Handlers]
      DTO[DTOs]
    end

    subgraph Core
      Inbound[Inbound Ports]
      Application[Application Services]
      Domain[Domain Models]
      Outbound[Outbound Ports]
    end

    subgraph Adapters
      Memory[Memory Persistence]
      Registry[YAML Registry]
      Evidence[Evidence Collectors]
      Demo[Demo Planner/Executor]
    end

    Router --> Middleware --> Handlers --> DTO --> Inbound
    Inbound --> Application --> Domain
    Application --> Outbound --> Adapters
```

Editable source:

- [backend-hexagonal.drawio](./backend-hexagonal.drawio)

## Investigation Sequence

```mermaid
sequenceDiagram
    participant User
    participant HTTP
    participant InvestigationUC
    participant Registry
    participant CompositeCollector
    participant EvidenceAdapters
    participant Repository

    User->>HTTP: POST /investigations/:id/evidence
    HTTP->>InvestigationUC: CollectEvidence(command)
    InvestigationUC->>Repository: Load investigation + incident
    InvestigationUC->>Registry: Load service profile + packs
    InvestigationUC->>CompositeCollector: Collect(request)
    CompositeCollector->>EvidenceAdapters: Collect read-only evidence
    EvidenceAdapters-->>CompositeCollector: Evidence[]
    CompositeCollector-->>InvestigationUC: Evidence[]
    InvestigationUC->>Repository: Update investigation
    InvestigationUC-->>HTTP: Investigation
    HTTP-->>User: Response
```

Editable source:

- [investigation-flow.drawio](./investigation-flow.drawio)
