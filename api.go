package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SetRequest represents a SET request
type SetRequest struct {
	Value string `json:"value"`
	TTL   *int   `json:"ttl,omitempty"` // TTL in seconds
}

// API represents the HTTP API server
type API struct {
	raftNode *RaftNode
	server   *http.Server
	logger   *logrus.Logger
}

// NewAPI creates a new API server
func NewAPI(raftNode *RaftNode, bindAddr string) *API {
	router := mux.NewRouter()
	
	api := &API{
		raftNode: raftNode,
		logger:   logrus.New(),
	}

	// Health check endpoint
	router.HandleFunc("/health", api.healthHandler).Methods("GET")
	
	// Cluster state endpoint
	router.HandleFunc("/cluster", api.clusterHandler).Methods("GET")
	
	// Key-value operations
	router.HandleFunc("/keys/{key}", api.getHandler).Methods("GET")
	router.HandleFunc("/keys/{key}", api.setHandler).Methods("PUT", "POST")
	router.HandleFunc("/keys/{key}", api.deleteHandler).Methods("DELETE")
	
	// List all keys
	router.HandleFunc("/keys", api.listKeysHandler).Methods("GET")

	api.server = &http.Server{
		Addr:    bindAddr,
		Handler: router,
	}

	return api
}

// Start starts the API server
func (a *API) Start() error {
	a.logger.Infof("Starting API server on %s", a.server.Addr)
	return a.server.ListenAndServe()
}

// Stop stops the API server
func (a *API) Stop() error {
	a.logger.Info("Stopping API server")
	return a.server.Close()
}

// healthHandler handles health check requests
func (a *API) healthHandler(w http.ResponseWriter, r *http.Request) {
	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"status":    "healthy",
			"node_id":   a.raftNode.config.NodeID,
			"is_leader": a.raftNode.IsLeader(),
			"leader":    a.raftNode.GetLeader(),
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// clusterHandler handles cluster state requests
func (a *API) clusterHandler(w http.ResponseWriter, r *http.Request) {
	state := a.raftNode.GetClusterState()
	
	response := APIResponse{
		Success: true,
		Data:    state,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// getHandler handles GET requests for keys
func (a *API) getHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]

	value, exists := a.raftNode.GetValue(key)
	
	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"key":    key,
			"value":  value,
			"exists": exists,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// setHandler handles SET requests for keys
func (a *API) setHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]

	var req SetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response := APIResponse{
			Success: false,
			Error:   fmt.Sprintf("Invalid JSON: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	var ttl *time.Duration
	if req.TTL != nil {
		duration := time.Duration(*req.TTL) * time.Second
		ttl = &duration
	}

	err := a.raftNode.SetValue(key, req.Value, ttl)
	if err != nil {
		response := APIResponse{
			Success: false,
			Error:   fmt.Sprintf("Failed to set value: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"key":   key,
			"value": req.Value,
			"ttl":   req.TTL,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// deleteHandler handles DELETE requests for keys
func (a *API) deleteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]

	err := a.raftNode.DeleteValue(key)
	if err != nil {
		response := APIResponse{
			Success: false,
			Error:   fmt.Sprintf("Failed to delete key: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"key":     key,
			"deleted": true,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// listKeysHandler handles listing all keys
func (a *API) listKeysHandler(w http.ResponseWriter, r *http.Request) {
	keys := a.raftNode.fsm.GetStore().GetAllKeys()
	
	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"keys": keys,
			"count": len(keys),
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
