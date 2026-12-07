package http

import (
	"encoding/json"
	"net/http"
	"strings"
)

type PaymentStatusRequest struct {
	PaymentID string `json:"payment_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
}

func PaymentStatusHandler(w http.ResponseWriter, r *http.Request) {
	var request PaymentStatusRequest

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "invalid request method", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(request.PaymentID) == "" {
		http.Error(w, "PaymentID should not be empty", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(request.UserID) == "" {
		http.Error(w, "UserID should not be empty", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(request.Status) == "" {
		http.Error(w, "Status should not be empty", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status": "received",
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		return
	}
}
