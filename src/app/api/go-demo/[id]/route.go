package route

import (
	"encoding/json"
	"net/http"
)

// GET /api/go-demo/123
func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]any{
		"id":     r.PathValue("id"),
		"params": ParamValues(r, "id"),
	})
}
