package executor

import (
	"context"
	"fmt"
	"time"

	"github.com/example/tracek8s/api/v1alpha1"
)

// Handler executes one fault against one target.
type Handler interface {
	Execute(ctx context.Context, target string, fault v1alpha1.FaultSpec) error
}

// Registry maps fault types to handlers.
type Registry struct {
	handlers map[v1alpha1.FaultType]Handler
}

func NewRegistry() *Registry { return &Registry{handlers: map[v1alpha1.FaultType]Handler{}} }

func (r *Registry) Register(kind v1alpha1.FaultType, h Handler) { r.handlers[kind] = h }

// Run executes all faults over selected targets.
func (r *Registry) Run(ctx context.Context, exp v1alpha1.ChaosExperiment, targets []string) error {
	for _, target := range targets {
		for _, f := range exp.Spec.Faults {
			h, ok := r.handlers[f.Type]
			if !ok {
				return fmt.Errorf("no handler registered for fault type %q", f.Type)
			}

			runCtx := ctx
			if d, err := time.ParseDuration(f.Duration.Duration); err == nil && d > 0 {
				var cancel context.CancelFunc
				runCtx, cancel = context.WithTimeout(ctx, d)
				err = h.Execute(runCtx, target, f)
				cancel()
				if err != nil {
					return err
				}
				continue
			}
			if err := h.Execute(runCtx, target, f); err != nil {
				return err
			}
		}
	}
	return nil
}

// NoopHandler is a safe default for scaffolding/integration tests.
type NoopHandler struct{}

func (NoopHandler) Execute(context.Context, string, v1alpha1.FaultSpec) error { return nil }
