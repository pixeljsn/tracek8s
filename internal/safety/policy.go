package safety

import (
	"fmt"

	"github.com/example/tracek8s/api/v1alpha1"
)

// ValidateExecution blocks unsafe experiments for a target namespace.
func ValidateExecution(exp v1alpha1.ChaosExperiment, targetNamespace string) error {
	if exp.Spec.Safety.EmergencyStop {
		return fmt.Errorf("execution blocked: emergency stop is enabled")
	}
	for _, ns := range exp.Spec.Safety.ProtectedNamespaces {
		if ns == targetNamespace {
			return fmt.Errorf("execution blocked: namespace %q is protected", targetNamespace)
		}
	}
	return nil
}
