package route

import (
	"encoding/json"
	"net/http"
	"runtime"
	"time"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// GET /api/go-demo?name=你好
func GET(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "世界"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Xin chào từ Go! 你好, " + name,
		"runtime": runtime.Version(),
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

// POST /api/go-demo  {"hanzi":"你好"}
func POST(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Hanzi string `json:"hanzi"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Hanzi == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "hanzi is required"})
		return
	}
	runes := []rune(body.Hanzi)
	writeJSON(w, http.StatusOK, map[string]any{
		"hanzi":      body.Hanzi,
		"characters": len(runes),
	})
}
