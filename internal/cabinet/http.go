package cabinet

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

type createSessionRequest struct {
	GameID                 string `json:"gameId"`
	SimulateStartupFailure bool   `json:"simulateStartupFailure"`
}

// NewHandler serves the session API with a simulated N64.
func NewHandler(ctx context.Context, gameID string, logger *slog.Logger) http.Handler {
	service := &sessionService{
		ctx:      ctx,
		adapter:  fakeN64{},
		logger:   logger,
		sessions: make(map[string]session),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()

		var request createSessionRequest
		if err := decoder.Decode(&request); err != nil || decoder.Decode(new(any)) != io.EOF {
			writeProblem(w, http.StatusBadRequest, "Send one JSON object with a gameId and an optional simulateStartupFailure flag.")
			return
		}
		if request.GameID != gameID {
			writeProblem(w, http.StatusBadRequest, "Select the configured N64 game.")
			return
		}

		created, err := service.start(request.GameID, request.SimulateStartupFailure)
		if err != nil {
			writeProblem(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Location", "/api/sessions/"+created.ID)
		writeJSON(w, http.StatusCreated, "application/json", created)
	})
	mux.HandleFunc("GET /api/sessions/{id}", func(w http.ResponseWriter, r *http.Request) {
		current, found := service.get(r.PathValue("id"))
		if !found {
			writeProblem(w, http.StatusNotFound, errSessionNotFound.Error())
			return
		}
		writeJSON(w, http.StatusOK, "application/json", current)
	})
	mux.HandleFunc("DELETE /api/sessions/{id}", func(w http.ResponseWriter, r *http.Request) {
		err := service.stop(r.Context(), r.PathValue("id"))
		switch {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, errSessionNotFound):
			writeProblem(w, http.StatusNotFound, err.Error())
		case errors.Is(err, errSessionBusy):
			writeProblem(w, http.StatusConflict, err.Error())
		default:
			logger.Error("N64 stop failed", "session_id", r.PathValue("id"), "error", err)
			writeProblem(w, http.StatusInternalServerError, "The N64 adapter could not stop the session.")
		}
	})
	return mux
}

func writeProblem(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, "application/problem+json", map[string]any{
		"title":  http.StatusText(status),
		"status": status,
		"detail": detail,
	})
}

func writeJSON(w http.ResponseWriter, status int, contentType string, body any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
