"use client";

import { FormEvent, useState } from "react";
import { Layers, Plus, Server } from "lucide-react";
import type { CreateServiceInput, ServiceProfile, ViewState } from "@/lib/types";

export function ServiceList({
  busy,
  selectedServiceID,
  services,
  state,
  onCreate,
  onSelect
}: {
  busy?: boolean;
  selectedServiceID?: string;
  services: ServiceProfile[];
  state: ViewState;
  onCreate: (input: CreateServiceInput) => void;
  onSelect: (serviceID: string) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const [id, setID] = useState("");
  const [name, setName] = useState("");
  const [environment, setEnvironment] = useState("");
  const [namespace, setNamespace] = useState("");
  const [selectors, setSelectors] = useState("app=");
  const [packs, setPacks] = useState("kubernetes, observability");
  const [signals, setSignals] = useState("");
  const [metadata, setMetadata] = useState("");
  const canCreate = id.trim() && name.trim() && environment.trim() && namespace.trim() && Object.keys(parsePairs(selectors)).length > 0 && parseList(packs).length > 0;

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canCreate) {
      return;
    }
    onCreate({
      id: id.trim(),
      name: name.trim(),
      environment: environment.trim(),
      namespace: namespace.trim(),
      selectors: parsePairs(selectors),
      pack_ids: parseList(packs),
      signals: parsePairs(signals),
      metadata: parsePairs(metadata)
    });
    setID("");
    setName("");
    setEnvironment("");
    setNamespace("");
    setSelectors("app=");
    setSignals("");
    setMetadata("");
    setExpanded(false);
  }

  return (
    <section className="panel service-panel">
      <div className="panel-heading">
        <div>
          <h2>Registered Services</h2>
          <p>Services returned by the CloudPilot backend catalog.</p>
        </div>
        <Server size={18} />
      </div>
      <button className="primary-action full-width" type="button" onClick={() => setExpanded((value) => !value)}>
        <Plus size={16} />
        Register service
      </button>
      {expanded ? (
        <form className="service-form" onSubmit={submit}>
          <input value={id} onChange={(event) => setID(event.target.value)} placeholder="Service ID" disabled={busy} />
          <input value={name} onChange={(event) => setName(event.target.value)} placeholder="Display name" disabled={busy} />
          <input value={environment} onChange={(event) => setEnvironment(event.target.value)} placeholder="Environment" disabled={busy} />
          <input value={namespace} onChange={(event) => setNamespace(event.target.value)} placeholder="Namespace" disabled={busy} />
          <input value={selectors} onChange={(event) => setSelectors(event.target.value)} placeholder="Selectors: app=checkout,tier=api" disabled={busy} />
          <input value={packs} onChange={(event) => setPacks(event.target.value)} placeholder="Packs: kubernetes,observability" disabled={busy} />
          <input value={signals} onChange={(event) => setSignals(event.target.value)} placeholder="Signals: error_rate=query" disabled={busy} />
          <input value={metadata} onChange={(event) => setMetadata(event.target.value)} placeholder="Metadata: team=payments" disabled={busy} />
          <button className="primary-action" type="submit" disabled={busy || !canCreate}>Save service</button>
        </form>
      ) : null}
      {state === "loading" ? <div className="empty-state">Loading registered services...</div> : null}
      {state === "empty" ? <div className="empty-state">No services are registered for this user.</div> : null}
      {state === "error" ? <div className="empty-state">Unable to load services. Confirm the backend exposes `/api/v1/services` and your API key is valid.</div> : null}
      <div className="service-list">
        {services.map((service) => (
          <button className={`service-row ${service.id === selectedServiceID ? "selected" : ""}`} key={`${service.id}:${service.environment}`} onClick={() => onSelect(service.id)}>
            <div className="service-icon"><Layers size={16} /></div>
            <div>
              <strong>{service.name}</strong>
              <span>{service.id} · {service.environment}</span>
            </div>
            <small>{service.namespace}</small>
          </button>
        ))}
      </div>
    </section>
  );
}

function parseList(value: string) {
  return value.split(",").map((item) => item.trim()).filter(Boolean);
}

function parsePairs(value: string) {
  return value.split(",").reduce<Record<string, string>>((result, pair) => {
    const [key, ...rest] = pair.split("=");
    const cleanKey = key?.trim();
    const cleanValue = rest.join("=").trim();
    if (cleanKey && cleanValue) {
      result[cleanKey] = cleanValue;
    }
    return result;
  }, {});
}
