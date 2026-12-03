package handlers_test

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/metal-stack/metal-robot/pkg/webhooks/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	log := slog.Default()
	const servePath = "path-a"

	tests := []struct {
		name   string
		testFn func(t *testing.T, registry *handlers.Registry)
	}{
		{
			name: "no events",
			testFn: func(t *testing.T, registry *handlers.Registry) {
				registry.RunHandlers(log, servePath, &github.ReleaseEvent{
					Action: new("open"),
				})
			},
		},
		{
			name: "different events",
			testFn: func(t *testing.T, registry *handlers.Registry) {
				var wg sync.WaitGroup

				wg.Add(2)

				registry.AddHandler("handler-a", servePath, &noopHandler{}, func(event *github.ReleaseEvent) (*noopHandlerParams, error) {
					require.NotNil(t, event.Action)
					assert.Equal(t, "open", *event.Action)
					return &noopHandlerParams{
						callbackFn: func() error {
							wg.Done()
							return nil
						},
					}, nil
				})

				registry.AddHandler("handler-a", servePath, &noopHandler{}, func(event *github.ReleaseEvent) (*noopHandlerParams, error) {
					require.NotNil(t, event.Action)
					assert.Equal(t, "open", *event.Action)
					return &noopHandlerParams{
						callbackFn: func() error {
							wg.Done()
							return nil
						},
					}, nil
				})

				registry.AddHandler("handler-b", servePath, &noopHandler{}, func(event *github.RepositoryEvent) (*noopHandlerParams, error) {
					assert.Fail(t, "this should not be called")
					return &noopHandlerParams{
						callbackFn: func() error {
							t.Fail()
							return fmt.Errorf("should not be called")
						},
					}, nil
				})

				registry.AddHandler("handler-a", "/different-path/", &noopHandler{}, func(event *github.RepositoryEvent) (*noopHandlerParams, error) {
					assert.Fail(t, "this should not be called")
					return &noopHandlerParams{
						callbackFn: func() error {
							t.Fail()
							return fmt.Errorf("should not be called")
						},
					}, nil
				})

				registry.RunHandlers(log, servePath, &github.ReleaseEvent{
					Action: new("open"),
				})

				wg.Wait()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := handlers.NewRegistry()

			defer registry.Clear()

			tt.testFn(t, registry)
		})
	}
}

type noopHandler struct{}

type noopHandlerParams struct {
	callbackFn func() error
}

func (*noopHandler) Handle(ctx context.Context, log *slog.Logger, params *noopHandlerParams) error {
	return params.callbackFn()
}
