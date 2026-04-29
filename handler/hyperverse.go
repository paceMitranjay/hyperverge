package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type tokenRequest struct {
	Email                string `json:"email,omitempty"`
	AppID                string `json:"appId"`
	AppKey               string `json:"appKey"`
	Expiry               int    `json:"expiry"`
	TransactionID        string `json:"transactionId"`
	WorkflowID           string `json:"workflowId"`
	AuthenticateOnResume string `json:"authenticateOnResume"`
}

type frontendRequest struct {
	Email         string `json:"email"`
	TransactionID string `json:"transactionId"`
}

const hypervergeTokenURL = "https://ind-state.idv.hyperverge.co/v2/auth/token"

func HyperverseHandler(w http.ResponseWriter, r *http.Request) {
	var req frontendRequest
	fmt.Println("Received request: ", req)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "mobile or email is required", http.StatusBadRequest)
		return
	}

	appID := os.Getenv("HYPERVERGE_APP_ID")
	appKey := os.Getenv("HYPERVERGE_APP_KEY")
	workflowID := os.Getenv("HYPERVERGE_WORKFLOW_ID")

	payload := tokenRequest{
		AppID:                appID,
		AppKey:               appKey,
		Expiry:               900,
		TransactionID:        req.TransactionID,
		WorkflowID:           workflowID,
		AuthenticateOnResume: "yes",
		Email:                req.Email,
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(hypervergeTokenURL, "application/json", bytes.NewReader(body))
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to call hyperverge: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var hvResp map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&hvResp); err != nil {
		http.Error(w, "failed to parse hyperverge response", http.StatusInternalServerError)
		return
	}

	if resp.StatusCode != http.StatusOK {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		json.NewEncoder(w).Encode(hvResp)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hvResp)
}
