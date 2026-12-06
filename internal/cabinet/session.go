package cabinet

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"sync"
)

type sessionState string

const (
	preparingGame   sessionState = "PreparingGame"
	waitingForVideo sessionState = "WaitingForVideo"
	running         sessionState = "Running"
	stopping        sessionState = "Stopping"
	completed       sessionState = "Completed"
	failed          sessionState = "Failed"
)

type session struct {
	ID      string       `json:"id"`
	GameID  string       `json:"gameId"`
	State   sessionState `json:"state"`
	Failure string       `json:"failure,omitempty"`
}

var (
	errCabinetReserved = errors.New("The cabinet is reserved by another session.")
	errSessionNotFound = errors.New("The session does not exist.")
	errSessionBusy     = errors.New("The session is starting or stopping.")
)

type sessionService struct {
	ctx     context.Context
	adapter n64Adapter
	logger  *slog.Logger

	// The same lock guards session snapshots and ownership of the physical cabinet.
	mu       sync.Mutex
	sessions map[string]session
	activeID string
}

func (service *sessionService) start(gameID string, simulateFailure bool) (session, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	if service.activeID != "" {
		return session{}, errCabinetReserved
	}

	next := session{ID: rand.Text(), GameID: gameID, State: preparingGame}
	service.sessions[next.ID] = next
	service.activeID = next.ID
	// Startup belongs to the server after POST returns, so it uses the server's context.
	go service.runStartup(next, simulateFailure)
	return next, nil
}

func (service *sessionService) get(id string) (session, bool) {
	service.mu.Lock()
	defer service.mu.Unlock()
	current, found := service.sessions[id]
	return current, found
}

func (service *sessionService) runStartup(current session, simulateFailure bool) {
	err := service.adapter.prepareGame(service.ctx, current.GameID)
	if err == nil {
		service.setState(current.ID, waitingForVideo, "")
		err = service.adapter.startAndWaitForVideo(service.ctx, simulateFailure)
	}
	if err != nil {
		message := "The N64 adapter failed during startup."
		switch {
		case errors.Is(err, errNoVideo):
			message = errNoVideo.Error()
		case errors.Is(err, context.Canceled):
			message = "The server shut down during startup."
		}
		service.logger.Warn("N64 startup failed", "session_id", current.ID, "error", err)
		service.setState(current.ID, failed, message)
		return
	}
	service.setState(current.ID, running, "")
}

func (service *sessionService) stop(ctx context.Context, id string) error {
	service.mu.Lock()
	current, found := service.sessions[id]
	switch {
	case !found:
		service.mu.Unlock()
		return errSessionNotFound
	case current.State == completed || current.State == failed:
		service.mu.Unlock()
		return nil
	case current.State != running:
		service.mu.Unlock()
		return errSessionBusy
	}

	current.State = stopping
	service.sessions[id] = current
	service.mu.Unlock()

	if err := service.adapter.stop(ctx); err != nil {
		service.setState(id, running, "")
		return err
	}
	service.setState(id, completed, "")
	return nil
}

func (service *sessionService) setState(id string, state sessionState, failure string) {
	service.mu.Lock()
	defer service.mu.Unlock()

	current := service.sessions[id]
	current.State = state
	current.Failure = failure
	service.sessions[id] = current
	if (state == failed || state == completed) && service.activeID == id {
		service.activeID = ""
	}
}
