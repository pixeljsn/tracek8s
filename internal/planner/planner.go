package planner

import (
	"fmt"

	"github.com/example/tracek8s/api/v1alpha1"
)

// Plan describes selected targets and actions for an experiment run.
type Plan struct {
	ExperimentName  string
	DryRun          bool
	TotalTargets    int
	AffectedTargets int
	Faults          []v1alpha1.FaultSpec
}

// Build computes blast-radius-aware target selection counts.
func Build(exp v1alpha1.ChaosExperiment, totalTargets int) (Plan, error) {
	if totalTargets < 0 {
		return Plan{}, fmt.Errorf("totalTargets must be >= 0")
	}

	affected := totalTargets
	if pct := exp.Spec.Safety.MaxAffectedPercent; pct > 0 && pct < 100 {
		affected = int((int64(totalTargets) * int64(pct)) / 100)
		if affected == 0 && totalTargets > 0 {
			affected = 1
		}
	}
	if max := exp.Spec.Safety.MaxConcurrentDisruption; max > 0 && affected > int(max) {
		affected = int(max)
	}

	return Plan{
		ExperimentName:  exp.ObjectMeta.Name,
		DryRun:          exp.Spec.DryRun,
		TotalTargets:    totalTargets,
		AffectedTargets: affected,
		Faults:          exp.Spec.Faults,
	}, nil
}
