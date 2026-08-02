/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

type Client interface {
	ListWorkloads(ctx context.Context, namespace string, selectors map[string]string) ([]Workload, error)
	ListPods(ctx context.Context, namespace string, selectors map[string]string) ([]Pod, error)
	ListEvents(ctx context.Context, namespace string, selectors map[string]string) ([]Event, error)
}

type KubectlClient struct {
	binary         string
	kubeconfigPath string
	contextName    string
}

type ClientOptions struct {
	Binary         string
	KubeconfigPath string
	ContextName    string
}

func NewKubectlClient(options ClientOptions) *KubectlClient {
	binary := validation.CleanString(options.Binary)
	if binary == "" {
		binary = "kubectl"
	}
	return &KubectlClient{
		binary:         binary,
		kubeconfigPath: validation.CleanString(options.KubeconfigPath),
		contextName:    validation.CleanString(options.ContextName),
	}
}

func (c *KubectlClient) ListWorkloads(ctx context.Context, namespace string, selectors map[string]string) ([]Workload, error) {
	var payload workloadListPayload
	if err := c.getJSON(ctx, namespace, "deployments,statefulsets,daemonsets", selectors, &payload); err != nil {
		return nil, err
	}
	items := make([]Workload, 0, len(payload.Items))
	for _, item := range payload.Items {
		items = append(items, Workload{
			Kind:                item.Kind,
			Name:                item.Metadata.Name,
			Namespace:           item.Metadata.Namespace,
			Generation:          item.Metadata.Generation,
			ObservedGeneration:  item.Status.ObservedGeneration,
			Replicas:            item.Status.Replicas,
			ReadyReplicas:       item.Status.ReadyReplicas,
			UpdatedReplicas:     item.Status.UpdatedReplicas,
			UnavailableReplicas: item.Status.UnavailableReplicas,
		})
	}
	return items, nil
}

func (c *KubectlClient) ListPods(ctx context.Context, namespace string, selectors map[string]string) ([]Pod, error) {
	var payload podListPayload
	if err := c.getJSON(ctx, namespace, "pods", selectors, &payload); err != nil {
		return nil, err
	}
	items := make([]Pod, 0, len(payload.Items))
	for _, item := range payload.Items {
		restarts := int32(0)
		readyContainers := int32(0)
		for _, status := range item.Status.ContainerStatuses {
			restarts += status.RestartCount
			if status.Ready {
				readyContainers++
			}
		}
		items = append(items, Pod{
			Name:            item.Metadata.Name,
			Namespace:       item.Metadata.Namespace,
			Phase:           item.Status.Phase,
			ReadyContainers: readyContainers,
			TotalContainers: int32(len(item.Status.ContainerStatuses)),
			RestartCount:    restarts,
		})
	}
	return items, nil
}

func (c *KubectlClient) ListEvents(ctx context.Context, namespace string, selectors map[string]string) ([]Event, error) {
	var payload eventListPayload
	if err := c.getJSON(ctx, namespace, "events", selectors, &payload); err != nil {
		return nil, err
	}
	items := make([]Event, 0, len(payload.Items))
	for _, item := range payload.Items {
		items = append(items, Event{
			Type:    item.Type,
			Reason:  item.Reason,
			Message: item.Message,
			Object:  fmt.Sprintf("%s/%s", item.InvolvedObject.Kind, item.InvolvedObject.Name),
		})
	}
	return items, nil
}

func (c *KubectlClient) getJSON(ctx context.Context, namespace string, resource string, selectors map[string]string, target any) error {
	args := []string{"get", resource, "-n", validation.CleanString(namespace), "-o", "json"}
	if c.kubeconfigPath != "" {
		args = append(args, "--kubeconfig", c.kubeconfigPath)
	}
	if c.contextName != "" {
		args = append(args, "--context", c.contextName)
	}
	selector := selectorString(selectors)
	if selector != "" {
		args = append(args, "-l", selector)
	}

	cmd := exec.CommandContext(ctx, c.binary, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kubectl get %s failed: %w: %s", resource, err, outputSnippet(output))
	}
	if err := json.Unmarshal(output, target); err != nil {
		return fmt.Errorf("decode kubectl %s output: %w: %s", resource, err, outputSnippet(output))
	}
	return nil
}

func outputSnippet(output []byte) string {
	const maxLength = 600
	trimmed := strings.TrimSpace(string(output))
	if trimmed == "" {
		return "no command output"
	}
	if len(trimmed) <= maxLength {
		return trimmed
	}
	return trimmed[:maxLength] + "...[truncated]"
}

func selectorString(selectors map[string]string) string {
	cleaned := validation.CleanMap(selectors)
	keys := make([]string, 0, len(cleaned))
	for key := range cleaned {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+cleaned[key])
	}
	return strings.Join(parts, ",")
}

type Workload struct {
	Kind                string
	Name                string
	Namespace           string
	Generation          int64
	ObservedGeneration  int64
	Replicas            int32
	ReadyReplicas       int32
	UpdatedReplicas     int32
	UnavailableReplicas int32
}

type Pod struct {
	Name            string
	Namespace       string
	Phase           string
	ReadyContainers int32
	TotalContainers int32
	RestartCount    int32
}

type Event struct {
	Type    string
	Reason  string
	Message string
	Object  string
}

type workloadListPayload struct {
	Items []struct {
		Kind     string `json:"kind"`
		Metadata struct {
			Name       string `json:"name"`
			Namespace  string `json:"namespace"`
			Generation int64  `json:"generation"`
		} `json:"metadata"`
		Status struct {
			ObservedGeneration  int64 `json:"observedGeneration"`
			Replicas            int32 `json:"replicas"`
			ReadyReplicas       int32 `json:"readyReplicas"`
			UpdatedReplicas     int32 `json:"updatedReplicas"`
			UnavailableReplicas int32 `json:"unavailableReplicas"`
		} `json:"status"`
	} `json:"items"`
}

type podListPayload struct {
	Items []struct {
		Metadata struct {
			Name      string `json:"name"`
			Namespace string `json:"namespace"`
		} `json:"metadata"`
		Status struct {
			Phase             string `json:"phase"`
			ContainerStatuses []struct {
				Ready        bool  `json:"ready"`
				RestartCount int32 `json:"restartCount"`
			} `json:"containerStatuses"`
		} `json:"status"`
	} `json:"items"`
}

type eventListPayload struct {
	Items []struct {
		Type           string `json:"type"`
		Reason         string `json:"reason"`
		Message        string `json:"message"`
		InvolvedObject struct {
			Kind string `json:"kind"`
			Name string `json:"name"`
		} `json:"involvedObject"`
	} `json:"items"`
}
