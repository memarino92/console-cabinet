package cabinet

import (
	"context"
	"errors"
	"time"
)

type n64Adapter interface {
	prepareGame(ctx context.Context, gameID string) error
	startAndWaitForVideo(ctx context.Context, simulateFailure bool) error
	stop(ctx context.Context) error
}

var errNoVideo = errors.New("The fake N64 did not produce a video signal.")

type fakeN64 struct{}

func (fakeN64) prepareGame(ctx context.Context, _ string) error {
	return wait(ctx, 250*time.Millisecond)
}

func (fakeN64) startAndWaitForVideo(ctx context.Context, simulateFailure bool) error {
	if err := wait(ctx, 500*time.Millisecond); err != nil {
		return err
	}
	if simulateFailure {
		return errNoVideo
	}
	return nil
}

func (fakeN64) stop(ctx context.Context) error {
	return ctx.Err()
}

func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
