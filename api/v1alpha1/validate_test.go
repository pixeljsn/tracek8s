package v1alpha1

import "testing"

func validExperiment() ChaosExperiment {
	return ChaosExperiment{
		ObjectMeta: ObjectMeta{Name: "basic"},
		Spec: ChaosExperimentSpec{
			Faults: []FaultSpec{{Type: FaultPodKill, Mode: FaultModeOne}},
			Safety: SafetySpec{MaxAffectedPercent: 25, MaxConcurrentDisruption: 1},
		},
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*ChaosExperiment)
		wantErr bool
	}{
		{
			name:    "valid minimal",
			mutate:  func(*ChaosExperiment) {},
			wantErr: false,
		},
		{
			name: "missing name",
			mutate: func(e *ChaosExperiment) {
				e.ObjectMeta.Name = ""
			},
			wantErr: true,
		},
		{
			name: "no faults",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Faults = nil
			},
			wantErr: true,
		},
		{
			name: "invalid fault type",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Faults[0].Type = FaultType("Bad")
			},
			wantErr: true,
		},
		{
			name: "invalid fault mode",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Faults[0].Mode = FaultMode("Bad")
			},
			wantErr: true,
		},
		{
			name: "invalid safety percent",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Safety.MaxAffectedPercent = 101
			},
			wantErr: true,
		},
		{
			name: "invalid concurrency",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Safety.MaxConcurrentDisruption = -1
			},
			wantErr: true,
		},
		{
			name: "cron schedule valid",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Schedule = ScheduleSpec{Mode: ScheduleModeCron, Cron: "*/5 * * * *"}
			},
			wantErr: false,
		},
		{
			name: "cron schedule invalid",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Schedule = ScheduleSpec{Mode: ScheduleModeCron, Cron: "bad"}
			},
			wantErr: true,
		},
		{
			name: "interval schedule missing duration",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Schedule = ScheduleSpec{Mode: ScheduleModeInterval}
			},
			wantErr: true,
		},
		{
			name: "interval schedule with duration",
			mutate: func(e *ChaosExperiment) {
				e.Spec.Schedule = ScheduleSpec{Mode: ScheduleModeInterval, Interval: Duration{Duration: "30s"}}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp := validExperiment()
			tt.mutate(&exp)
			err := exp.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error=%v wantErr=%v", err, tt.wantErr)
			}
		})
	}
}
