package controller

import (
	"context"
	"testing"

	"github.com/example/tracek8s/api/v1alpha1"
	"github.com/example/tracek8s/internal/executor"
)

func TestReconcileDryRunCompletes(t *testing.T) {
	exp := v1alpha1.ChaosExperiment{
		ObjectMeta: v1alpha1.ObjectMeta{Name: "exp1"},
		Spec: v1alpha1.ChaosExperimentSpec{
			DryRun: true,
			Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}},
			Safety: v1alpha1.SafetySpec{MaxAffectedPercent: 50},
		},
	}

	r := Reconciler{Registry: executor.NewRegistry()}
	if err := r.Reconcile(context.Background(), &exp, "default", []string{"a", "b"}); err != nil {
		t.Fatalf("reconcile returned error: %v", err)
	}
	if exp.Status.Phase != v1alpha1.PhaseCompleted {
		t.Fatalf("phase=%s, want %s", exp.Status.Phase, v1alpha1.PhaseCompleted)
	}
	if exp.Status.AffectedTargets != 1 {
		t.Fatalf("affected=%d, want 1", exp.Status.AffectedTargets)
	}
}

func TestReconcileEmergencyStopAborts(t *testing.T) {
	exp := v1alpha1.ChaosExperiment{
		ObjectMeta: v1alpha1.ObjectMeta{Name: "exp2"},
		Spec: v1alpha1.ChaosExperimentSpec{
			Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}},
			Safety: v1alpha1.SafetySpec{EmergencyStop: true},
		},
	}

	r := Reconciler{Registry: executor.NewRegistry()}
	if err := r.Reconcile(context.Background(), &exp, "default", []string{"a"}); err == nil {
		t.Fatal("expected error")
	}
	if exp.Status.Phase != v1alpha1.PhaseAborted {
		t.Fatalf("phase=%s, want %s", exp.Status.Phase, v1alpha1.PhaseAborted)
	}
}
