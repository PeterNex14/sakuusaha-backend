package health

import (
	"context"
	"net/http"
	"time"

	"github.com/PeterNex14/sakuusaha-backend/internal/platform/httpjson"
)

// Response represents the payload returned by GET /healthz and GET /readyz.
type Response struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

// Pinger checks downstream dependency connectivity (such as PostgreSQL).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Handler serves liveness checks.
func Handler(w http.ResponseWriter, _ *http.Request) {
	httpjson.WriteJSON(w, http.StatusOK, Response{
		Status:  "ok",
		Service: "sakuusaha-backend",
	})
}

// ReadinessHandler serves GET /readyz by verifying database reachability.
func ReadinessHandler(pinger Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pinger == nil {
			httpjson.WriteError(w, http.StatusServiceUnavailable, "database_unavailable", "Database connection is not configured", nil)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := pinger.Ping(ctx); err != nil {
			httpjson.WriteError(w, http.StatusServiceUnavailable, "database_unavailable", "Database ping failed", nil)
			return
		}

		httpjson.WriteJSON(w, http.StatusOK, Response{
			Status:  "ok",
			Service: "sakuusaha-backend",
		})
	}
}
