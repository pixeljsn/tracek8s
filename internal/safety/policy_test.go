package safety

import (
	"testing"

	"github.com/example/tracek8s/api/v1alpha1"
)

func TestValidateExecution(t *testing.T) {
	exp := v1alpha1.ChaosExperiment{Spec: v1alpha1.ChaosExperimentSpec{Safety: v1alpha1.SafetySpec{ProtectedNamespaces: []string{"kube-system"}}}}
	if err := ValidateExecution(exp, "default"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := ValidateExecution(exp, "kube-system"); err == nil {
		t.Fatal("expected protected namespace error")
	}
}
