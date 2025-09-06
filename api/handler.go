package api


import (
	"net/http"
	"encoding/json"

	"file-organizer/organizer"
)


type Request struct {
	Path string `json:"path"`
	Apply bool   `json:"apply"`
}

type Response struct {
	// Message string `json:"message"`

	Before map[string][]string `json:"before"`
	After  map[string][]string `json:"after"`
}


func OrganizeHandler(w http.ResponseWriter, r *http.Request) {
	var req Request
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "❌ Invalid request payload", http.StatusBadRequest)
		return
	}

	// Scan
	before, err := organizer.Scan(req.Path)
	if err != nil {
		http.Error(w, "❌ Error scanning directory: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// Organize with flag (simulate or apply)
	after, err := organizer.Organize(req.Path, req.Apply)
	if err != nil {
		http.Error(w, "Organize error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := Response{
		Before: before,
		After:  after,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}	// Message: "✅ Files organized successfully",

