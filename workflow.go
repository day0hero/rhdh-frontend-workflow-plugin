package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type WorkflowService struct {
	gitopsEnabled          bool
	gitopsWebhookURL       string
	aapEnabled            bool
	aapAPIURL             string
	aapToken              string
	openshiftPipelinesEnabled bool
	openshiftPipelinesAPIURL  string
	openshiftPipelinesToken   string
}

func NewWorkflowService() *WorkflowService {
	return &WorkflowService{
		gitopsEnabled:          os.Getenv("GITOPS_ENABLED") != "false",
		gitopsWebhookURL:       os.Getenv("GITOPS_WEBHOOK_URL"),
		aapEnabled:            os.Getenv("AAP_ENABLED") != "false",
		aapAPIURL:              os.Getenv("AAP_API_URL"),
		aapToken:               os.Getenv("AAP_TOKEN"),
		openshiftPipelinesEnabled: os.Getenv("OPENSHIFT_PIPELINES_ENABLED") != "false",
		openshiftPipelinesAPIURL:  os.Getenv("OPENSHIFT_PIPELINES_API_URL"),
		openshiftPipelinesToken:   os.Getenv("OPENSHIFT_PIPELINES_TOKEN"),
	}
}

func (ws *WorkflowService) TriggerWorkflow(form *RequestForm, commitHash string) error {
	switch form.WorkflowType {
	case "gitops":
		return ws.triggerGitOpsWorkflow(form, commitHash)
	case "aap":
		return ws.triggerAAPWorkflow(form, commitHash)
	case "openshift-pipelines":
		return ws.triggerOpenShiftPipelinesWorkflow(form, commitHash)
	default:
		return fmt.Errorf("unknown workflow type: %s", form.WorkflowType)
	}
}

func (ws *WorkflowService) triggerGitOpsWorkflow(form *RequestForm, commitHash string) error {
	if !ws.gitopsEnabled || ws.gitopsWebhookURL == "" {
		return fmt.Errorf("GitOps workflow not configured")
	}

	payload := map[string]interface{}{
		"requestId":   form.ID,
		"title":       form.Title,
		"requestor":   form.Requestor,
		"commitHash":  commitHash,
		"workflowType": "gitops",
		"metadata":    form.Metadata,
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}

	return ws.sendWebhook(ws.gitopsWebhookURL, payload)
}

func (ws *WorkflowService) triggerAAPWorkflow(form *RequestForm, commitHash string) error {
	if !ws.aapEnabled || ws.aapAPIURL == "" {
		return fmt.Errorf("AAP workflow not configured")
	}

	// Ansible Automation Platform API call
	payload := map[string]interface{}{
		"extra_vars": map[string]interface{}{
			"request_id":   form.ID,
			"title":        form.Title,
			"description":  form.Description,
			"requestor":    form.Requestor,
			"commit_hash":  commitHash,
			"metadata":     form.Metadata,
		},
	}

	// Determine job template from metadata or use default
	jobTemplate := "request-portal-workflow"
	if template, ok := form.Metadata["job_template"].(string); ok && template != "" {
		jobTemplate = template
	}

	url := fmt.Sprintf("%s/api/v2/job_templates/%s/launch/", ws.aapAPIURL, jobTemplate)
	return ws.sendAuthenticatedRequest("POST", url, ws.aapToken, payload)
}

func (ws *WorkflowService) triggerOpenShiftPipelinesWorkflow(form *RequestForm, commitHash string) error {
	if !ws.openshiftPipelinesEnabled || ws.openshiftPipelinesAPIURL == "" {
		return fmt.Errorf("OpenShift Pipelines workflow not configured")
	}

	// OpenShift Pipelines (Tekton) API call
	namespace := "default"
	if ns, ok := form.Metadata["namespace"].(string); ok && ns != "" {
		namespace = ns
	}

	pipelineRun := map[string]interface{}{
		"apiVersion": "tekton.dev/v1beta1",
		"kind":       "PipelineRun",
		"metadata": map[string]interface{}{
			"name":      fmt.Sprintf("request-%s", form.ID),
			"namespace": namespace,
		},
		"spec": map[string]interface{}{
			"pipelineRef": map[string]interface{}{
				"name": "request-portal-pipeline",
			},
			"params": []map[string]interface{}{
				{"name": "request-id", "value": form.ID},
				{"name": "title", "value": form.Title},
				{"name": "requestor", "value": form.Requestor},
				{"name": "commit-hash", "value": commitHash},
			},
		},
	}

	url := fmt.Sprintf("%s/apis/tekton.dev/v1beta1/namespaces/%s/pipelineruns", 
		ws.openshiftPipelinesAPIURL, namespace)
	return ws.sendAuthenticatedRequest("POST", url, ws.openshiftPipelinesToken, pipelineRun)
}

func (ws *WorkflowService) sendWebhook(url string, payload map[string]interface{}) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (ws *WorkflowService) sendAuthenticatedRequest(method, url, token string, payload map[string]interface{}) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
