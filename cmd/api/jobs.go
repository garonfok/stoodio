package main

import (
	"api/internal/modules/schedules"
	"context"
	"log/slog"
	"time"
)

// runEvery runs a job straight away, and then once every interval until ctx is
// cancelled. Runs never overlap
func runEvery(ctx context.Context, interval time.Duration, job func(ctx context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		job(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// completePastLessons can partly succeed, so it logs both what it did and what
// went wrong
func completePastLessons(ctx context.Context, service schedules.Service) {
	completed, err := service.CompletePastLessons(ctx)
	if completed > 0 {
		slog.InfoContext(ctx, "Completed past lessons", "count", completed)
	}
	if err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, "Failed to complete some past lessons", "error", err)
	}
}
