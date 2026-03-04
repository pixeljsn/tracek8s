package planner

import (
	"testing"

	"github.com/example/tracek8s/api/v1alpha1"
)

func TestBuildBlastRadius(t *testing.T) {
	exp := v1alpha1.ChaosExperiment{
		ObjectMeta: v1alpha1.ObjectMeta{Name: "exp"},
		Spec: v1alpha1.ChaosExperimentSpec{
			Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}},
			Safety: v1alpha1.SafetySpec{MaxAffectedPercent: 25, MaxConcurrentDisruption: 3},
		},
	}
	p, err := Build(exp, 20)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if p.AffectedTargets != 3 {
		t.Fatalf("affected=%d want=3", p.AffectedTargets)
	}
}
