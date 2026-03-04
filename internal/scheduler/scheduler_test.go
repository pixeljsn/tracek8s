package scheduler

import (
	"testing"
	"time"

	"github.com/example/tracek8s/api/v1alpha1"
)

func TestNextRunInterval(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	spec := v1alpha1.ScheduleSpec{Mode: v1alpha1.ScheduleModeInterval, Interval: v1alpha1.Duration{Duration: "10m"}}
	next, ok, err := NextRun(spec, now, nil)
	if err != nil || !ok {
		t.Fatalf("err=%v ok=%v", err, ok)
	}
	if !next.Equal(now) {
		t.Fatalf("next=%v want=%v", next, now)
	}
}

func TestNextRunCronStep(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC)
	next, ok, err := NextRun(v1alpha1.ScheduleSpec{Mode: v1alpha1.ScheduleModeCron, Cron: "*/5 * * * *"}, now, nil)
	if err != nil || !ok {
		t.Fatalf("err=%v ok=%v", err, ok)
	}
	if next.Minute()%5 != 0 {
		t.Fatalf("next minute=%d not aligned to step", next.Minute())
	}
}
