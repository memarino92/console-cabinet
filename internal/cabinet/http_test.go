package cabinet

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFailedStartReleasesCabinet(t *testing.T) {
	request := sessionRequests(t)
	failedLocation, first := request(http.MethodPost, "/api/sessions",
		`{"gameId":"demo-n64","simulateStartupFailure":true}`, http.StatusCreated)
	if first.State != "PreparingGame" || failedLocation != "/api/sessions/"+first.ID || first.ID == "" {
		t.Fatalf("unexpected initial session or Location: %+v, %q", first, failedLocation)
	}

	failedSession := waitForState(t, request, failedLocation, "Failed")
	if failedSession.Failure != "The fake N64 did not produce a video signal." {
		t.Fatalf("failure reason = %q, want the fake N64 video failure", failedSession.Failure)
	}

	const start = `{"gameId":"demo-n64"}`
	runningLocation, second := request(http.MethodPost, "/api/sessions", start, http.StatusCreated)
	if second.ID == "" || second.ID == first.ID || runningLocation != "/api/sessions/"+second.ID {
		t.Fatalf("expected a new session after failure, got %+v, %q", second, runningLocation)
	}
	waitForState(t, request, runningLocation, "Running")

	// Stopping an old failed session must not release the new session's reservation.
	request(http.MethodDelete, failedLocation, "", http.StatusNoContent)
	request(http.MethodPost, "/api/sessions", start, http.StatusConflict)

	request(http.MethodDelete, runningLocation, "", http.StatusNoContent)
	_, stopped := request(http.MethodGet, runningLocation, "", http.StatusOK)
	if stopped.State != "Completed" {
		t.Fatalf("stopped session state = %q, want Completed", stopped.State)
	}
}

type sessionRequest func(method, path, body string, wantStatus int) (string, session)

func sessionRequests(t *testing.T) sessionRequest {
	t.Helper()
	baseURL := strings.TrimRight(os.Getenv("CABINET_TEST_URL"), "/")
	client := &http.Client{Timeout: 3 * time.Second}
	handler := NewHandler(t.Context(), "demo-n64", slog.New(slog.NewTextHandler(io.Discard, nil)))

	return func(method, path, body string, wantStatus int) (string, session) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, baseURL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}

		var response *http.Response
		if baseURL == "" {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			response = recorder.Result()
		} else {
			response, err = client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
		}
		defer response.Body.Close()

		payload, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != wantStatus {
			t.Fatalf("%s %s returned %d, want %d: %s", method, path, response.StatusCode, wantStatus, payload)
		}

		var current session
		if wantStatus == http.StatusOK || wantStatus == http.StatusCreated {
			if err := json.Unmarshal(payload, &current); err != nil {
				t.Fatalf("decode session response: %v", err)
			}
		}
		return response.Header.Get("Location"), current
	}
}

func waitForState(t *testing.T, request sessionRequest, location string, want sessionState) session {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, current := request(http.MethodGet, location, "", http.StatusOK)
		if current.State == want {
			return current
		}
		if current.State == failed || current.State == completed || time.Now().After(deadline) {
			t.Fatalf("session %s reached %s, want %s (failure: %q)", location, current.State, want, current.Failure)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
