package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/google/uuid"
)

const (
	defaultPort = "8080"
)

type RequestForm struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Requestor   string                 `json:"requestor"`
	WorkflowType string                `json:"workflowType"` // gitops, aap, openshift-pipelines
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   string                 `json:"createdAt"`
}

type SubmitResponse struct {
	Success   bool   `json:"success"`
	RequestID string `json:"requestId"`
	Message   string `json:"message"`
	GitCommit string `json:"gitCommit,omitempty"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/request-portal").Subrouter()
	api.HandleFunc("/health", healthHandler).Methods("GET")
	api.HandleFunc("/submit", submitRequestHandler).Methods("POST")
	api.HandleFunc("/requests/{id}", getRequestHandler).Methods("GET")

	// CORS middleware
	r.Use(corsMiddleware)

	log.Printf("Request Portal Plugin backend starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Service: "request-portal-plugin",
		Version: "0.1.0",
	})
}

func submitRequestHandler(w http.ResponseWriter, r *http.Request) {
	var form RequestForm
	if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if form.Title == "" || form.Requestor == "" || form.WorkflowType == "" {
		http.Error(w, "Missing required fields: title, requestor, workflowType", http.StatusBadRequest)
		return
	}

	// Generate ID and timestamp
	form.ID = uuid.New().String()
	form.CreatedAt = time.Now().UTC().Format(time.RFC3339)

	// Commit to git
	gitService := NewGitService()
	commitHash, err := gitService.CommitRequest(&form)
	if err != nil {
		log.Printf("Error committing to git: %v", err)
		http.Error(w, fmt.Sprintf("Failed to commit request: %v", err), http.StatusInternalServerError)
		return
	}

	// Trigger workflow based on type
	workflowService := NewWorkflowService()
	if err := workflowService.TriggerWorkflow(&form, commitHash); err != nil {
		log.Printf("Warning: Failed to trigger workflow: %v", err)
		// Don't fail the request if workflow trigger fails
	}

	response := SubmitResponse{
		Success:   true,
		RequestID: form.ID,
		Message:   "Request submitted successfully",
		GitCommit: commitHash,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func getRequestHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	requestID := vars["id"]

	gitService := NewGitService()
	request, err := gitService.GetRequest(requestID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Request not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(request)
}
