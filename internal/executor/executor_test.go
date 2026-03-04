package executor

import (
	"context"
	"errors"
	"testing"

	"github.com/example/tracek8s/api/v1alpha1"
)

type fakeHandler struct{ err error }

func (f fakeHandler) Execute(context.Context, string, v1alpha1.FaultSpec) error { return f.err }

func TestRunMissingHandler(t *testing.T) {
	r := NewRegistry()
	exp := v1alpha1.ChaosExperiment{Spec: v1alpha1.ChaosExperimentSpec{Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}}}}
	if err := r.Run(context.Background(), exp, []string{"a"}); err == nil {
		t.Fatal("expected missing handler error")
	}
}

func TestRunHandlerError(t *testing.T) {
	r := NewRegistry()
	r.Register(v1alpha1.FaultPodKill, fakeHandler{err: errors.New("boom")})
	exp := v1alpha1.ChaosExperiment{Spec: v1alpha1.ChaosExperimentSpec{Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}}}}
	if err := r.Run(context.Background(), exp, []string{"a"}); err == nil {
		t.Fatal("expected handler error")
	}
}

func TestRunSuccess(t *testing.T) {
	r := NewRegistry()
	r.Register(v1alpha1.FaultPodKill, NoopHandler{})
	exp := v1alpha1.ChaosExperiment{Spec: v1alpha1.ChaosExperimentSpec{Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}}}}
	if err := r.Run(context.Background(), exp, []string{"a", "b"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
