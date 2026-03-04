package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/example/tracek8s/api/v1alpha1"
	"github.com/example/tracek8s/internal/executor"
	"github.com/example/tracek8s/internal/planner"
	"github.com/example/tracek8s/internal/safety"
)

// Reconciler coordinates safety checks, planning, execution, and status updates.
type Reconciler struct {
	Registry *executor.Registry
}

func (r Reconciler) Reconcile(ctx context.Context, exp *v1alpha1.ChaosExperiment, namespace string, targets []string) error {
	if err := exp.Validate(); err != nil {
		exp.Status.Phase = v1alpha1.PhaseFailed
		exp.Status.LastError = err.Error()
		return err
	}
	if err := safety.ValidateExecution(*exp, namespace); err != nil {
		exp.Status.Phase = v1alpha1.PhaseAborted
		exp.Status.LastError = err.Error()
		return err
	}

	p, err := planner.Build(*exp, len(targets))
	if err != nil {
		exp.Status.Phase = v1alpha1.PhaseFailed
		exp.Status.LastError = err.Error()
		return err
	}

	now := time.Now()
	exp.Status.StartTime = &now
	exp.Status.Phase = v1alpha1.PhaseRunning
	if p.DryRun {
		exp.Status.AffectedTargets = int32(p.AffectedTargets)
		exp.Status.Phase = v1alpha1.PhaseCompleted
		end := time.Now()
		exp.Status.EndTime = &end
		return nil
	}

	if r.Registry == nil {
		return fmt.Errorf("registry is nil")
	}
	if p.AffectedTargets > len(targets) {
		p.AffectedTargets = len(targets)
	}
	if err := r.Registry.Run(ctx, *exp, targets[:p.AffectedTargets]); err != nil {
		exp.Status.Phase = v1alpha1.PhaseFailed
		exp.Status.LastError = err.Error()
		return err
	}

	exp.Status.AffectedTargets = int32(p.AffectedTargets)
	exp.Status.Phase = v1alpha1.PhaseCompleted
	end := time.Now()
	exp.Status.EndTime = &end
	return nil
}
