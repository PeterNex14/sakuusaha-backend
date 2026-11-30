package health

import (
	"net/http"

	"github.com/PeterNex14/sakuusaha-backend/internal/platform/httpjson"
)

// Response represents the payload returned by GET /healthz.
type Response struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

// Handler serves liveness checks.
func Handler(w http.ResponseWriter, _ *http.Request) {
	httpjson.WriteJSON(w, http.StatusOK, Response{
		Status:  "ok",
		Service: "sakuusaha-backend",
	})
}
