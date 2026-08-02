/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package kubernetes

import (
	"context"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type EvidenceCollector struct {
	reader outbound.WorkloadReader
}

var _ outbound.EvidenceCollector = (*EvidenceCollector)(nil)

func NewEvidenceCollector(client Client) *EvidenceCollector {
	return &EvidenceCollector{
		reader: NewWorkloadReader(client),
	}
}

func (c *EvidenceCollector) Name() string {
	return "kubernetes-readonly"
}

func (c *EvidenceCollector) Supports(_ context.Context, request outbound.EvidenceCollectionRequest) bool {
	if request.Service == nil {
		return false
	}
	for _, pack := range request.Packs {
		if pack != nil && pack.HasCapability(packdomain.Capability("collect_evidence")) && pack.ID() == packdomain.ID("kubernetes") {
			return true
		}
	}
	return false
}

func (c *EvidenceCollector) Collect(ctx context.Context, request outbound.EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	return c.reader.ReadWorkloads(ctx, request.Service)
}

type WorkloadReader struct {
	client Client
}

var _ outbound.WorkloadReader = (*WorkloadReader)(nil)

func NewWorkloadReader(client Client) *WorkloadReader {
	return &WorkloadReader{client: client}
}

func (r *WorkloadReader) ReadWorkloads(ctx context.Context, profile *servicedomain.Profile) ([]investigation.Evidence, error) {
	if profile == nil {
		return nil, fmt.Errorf("kubernetes workload reader: service profile is required")
	}
	namespace := profile.Namespace()
	selectors := profile.Selectors()

	workloads, err := r.client.ListWorkloads(ctx, namespace, selectors)
	if err != nil {
		return nil, err
	}
	pods, err := r.client.ListPods(ctx, namespace, selectors)
	if err != nil {
		return nil, err
	}
	events, err := r.client.ListEvents(ctx, namespace, selectors)
	if err != nil {
		return nil, err
	}

	items := []investigation.Evidence{}
	workloadEvidence, err := workloadEvidence(profile, workloads)
	if err != nil {
		return nil, err
	}
	items = append(items, workloadEvidence)

	podEvidence, err := podEvidence(profile, pods)
	if err != nil {
		return nil, err
	}
	items = append(items, podEvidence)

	if len(events) > 0 {
		eventEvidence, err := eventEvidence(profile, events)
		if err != nil {
			return nil, err
		}
		items = append(items, eventEvidence)
	}

	return items, nil
}

func workloadEvidence(profile *servicedomain.Profile, workloads []Workload) (investigation.Evidence, error) {
	severity := investigation.SeverityInfo
	confidence := investigation.Confidence(0.55)
	summaries := make([]string, 0, len(workloads))

	for _, workload := range workloads {
		status := fmt.Sprintf("%s/%s ready %d/%d updated %d unavailable %d", workload.Kind, workload.Name, workload.ReadyReplicas, workload.Replicas, workload.UpdatedReplicas, workload.UnavailableReplicas)
		if workload.UnavailableReplicas > 0 || workload.ReadyReplicas < workload.Replicas || workload.ObservedGeneration < workload.Generation {
			severity = investigation.SeverityWarning
			confidence = 0.82
		}
		summaries = append(summaries, status)
	}
	if len(summaries) == 0 {
		summaries = append(summaries, "No matching Kubernetes workloads were found.")
		severity = investigation.SeverityWarning
		confidence = 0.74
	}

	return investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         investigation.EvidenceID(fmt.Sprintf("ev-kubernetes-workloads-%s", profile.ID())),
		Source:     "Kubernetes",
		Query:      fmt.Sprintf("kubectl get deployments,statefulsets,daemonsets -n %s -l %s", profile.Namespace(), selectorString(profile.Selectors())),
		RawRef:     fmt.Sprintf("kubernetes://namespace/%s/workloads", profile.Namespace()),
		Summary:    strings.Join(summaries, "; "),
		Severity:   severity,
		Confidence: confidence,
	})
}

func podEvidence(profile *servicedomain.Profile, pods []Pod) (investigation.Evidence, error) {
	severity := investigation.SeverityInfo
	confidence := investigation.Confidence(0.58)
	notReady := int32(0)
	restarts := int32(0)
	for _, pod := range pods {
		restarts += pod.RestartCount
		if pod.Phase != "Running" || pod.ReadyContainers < pod.TotalContainers {
			notReady++
		}
	}
	if notReady > 0 || restarts > 0 {
		severity = investigation.SeverityWarning
		confidence = 0.84
	}
	summary := fmt.Sprintf("%d pods matched; %d pods not fully ready; %d total container restarts.", len(pods), notReady, restarts)
	if len(pods) == 0 {
		summary = "No matching Kubernetes pods were found."
		severity = investigation.SeverityWarning
		confidence = 0.76
	}

	return investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         investigation.EvidenceID(fmt.Sprintf("ev-kubernetes-pods-%s", profile.ID())),
		Source:     "Kubernetes",
		Query:      fmt.Sprintf("kubectl get pods -n %s -l %s", profile.Namespace(), selectorString(profile.Selectors())),
		RawRef:     fmt.Sprintf("kubernetes://namespace/%s/pods", profile.Namespace()),
		Summary:    summary,
		Severity:   severity,
		Confidence: confidence,
	})
}

func eventEvidence(profile *servicedomain.Profile, events []Event) (investigation.Evidence, error) {
	severity := investigation.SeverityInfo
	confidence := investigation.Confidence(0.62)
	summaries := make([]string, 0, len(events))
	for _, event := range events {
		if event.Type == "Warning" {
			severity = investigation.SeverityWarning
			confidence = 0.8
		}
		summaries = append(summaries, fmt.Sprintf("%s %s on %s: %s", event.Type, event.Reason, event.Object, event.Message))
	}

	return investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         investigation.EvidenceID(fmt.Sprintf("ev-kubernetes-events-%s", profile.ID())),
		Source:     "Kubernetes",
		Query:      fmt.Sprintf("kubectl get events -n %s -l %s", profile.Namespace(), selectorString(profile.Selectors())),
		RawRef:     fmt.Sprintf("kubernetes://namespace/%s/events", profile.Namespace()),
		Summary:    strings.Join(summaries, "; "),
		Severity:   severity,
		Confidence: confidence,
	})
}
