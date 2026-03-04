package v1alpha1

import (
	"fmt"
	"regexp"
	"strings"
)

var cronFieldPattern = regexp.MustCompile(`^\S+\s+\S+\s+\S+\s+\S+\s+\S+$`)

// Validate checks the top-level experiment spec for required fields and invariants.
func (e *ChaosExperiment) Validate() error {
	if strings.TrimSpace(e.ObjectMeta.Name) == "" {
		return fmt.Errorf("metadata.name is required")
	}

	if len(e.Spec.Faults) == 0 {
		return fmt.Errorf("spec.faults must contain at least one fault")
	}

	if err := validateFaults(e.Spec.Faults); err != nil {
		return err
	}

	if err := validateSchedule(e.Spec.Schedule); err != nil {
		return err
	}

	if err := validateSafety(e.Spec.Safety); err != nil {
		return err
	}

	return nil
}

func validateFaults(faults []FaultSpec) error {
	for i, f := range faults {
		if !isValidFaultType(f.Type) {
			return fmt.Errorf("spec.faults[%d].type is invalid: %q", i, f.Type)
		}
		if f.Mode != "" && !isValidFaultMode(f.Mode) {
			return fmt.Errorf("spec.faults[%d].mode is invalid: %q", i, f.Mode)
		}
	}
	return nil
}

func validateSchedule(s ScheduleSpec) error {
	if s.Mode == "" {
		return nil
	}

	if !isValidScheduleMode(s.Mode) {
		return fmt.Errorf("spec.schedule.mode is invalid: %q", s.Mode)
	}

	switch s.Mode {
	case ScheduleModeCron:
		if !cronFieldPattern.MatchString(strings.TrimSpace(s.Cron)) {
			return fmt.Errorf("spec.schedule.cron must be a 5-field cron expression")
		}
	case ScheduleModeInterval:
		if strings.TrimSpace(s.Interval.Duration) == "" {
			return fmt.Errorf("spec.schedule.interval.duration is required when mode=Interval")
		}
	}

	return nil
}

func validateSafety(s SafetySpec) error {
	if s.MaxAffectedPercent < 0 || s.MaxAffectedPercent > 100 {
		return fmt.Errorf("spec.safety.maxAffectedPercent must be between 0 and 100")
	}
	if s.MaxConcurrentDisruption < 0 {
		return fmt.Errorf("spec.safety.maxConcurrentDisruption must be >= 0")
	}
	return nil
}

func isValidFaultType(v FaultType) bool {
	switch v {
	case FaultPodKill, FaultContainerKill, FaultNetworkDelay, FaultNetworkLoss, FaultCPUStress, FaultMemoryStress, FaultNodeDrain:
		return true
	default:
		return false
	}
}

func isValidFaultMode(v FaultMode) bool {
	switch v {
	case FaultModeAll, FaultModeOne, FaultModeRandom, FaultModeFixed:
		return true
	default:
		return false
	}
}

func isValidScheduleMode(v ScheduleMode) bool {
	switch v {
	case ScheduleModeOnce, ScheduleModeInterval, ScheduleModeCron:
		return true
	default:
		return false
	}
}
