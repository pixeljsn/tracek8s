package scheduler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/example/tracek8s/api/v1alpha1"
)

// NextRun computes the next execution time; bool=false means no future run.
func NextRun(spec v1alpha1.ScheduleSpec, now time.Time, lastRun *time.Time) (time.Time, bool, error) {
	switch spec.Mode {
	case "", v1alpha1.ScheduleModeOnce:
		if lastRun != nil {
			return time.Time{}, false, nil
		}
		if spec.StartAt != nil && now.Before(*spec.StartAt) {
			return *spec.StartAt, true, nil
		}
		return now, true, nil
	case v1alpha1.ScheduleModeInterval:
		d, err := time.ParseDuration(spec.Interval.Duration)
		if err != nil || d <= 0 {
			return time.Time{}, false, fmt.Errorf("invalid interval duration")
		}
		if lastRun == nil {
			return now, true, nil
		}
		return lastRun.Add(d), true, nil
	case v1alpha1.ScheduleModeCron:
		return nextCron(spec.Cron, now)
	default:
		return time.Time{}, false, fmt.Errorf("unsupported schedule mode %q", spec.Mode)
	}
}

func nextCron(expr string, now time.Time) (time.Time, bool, error) {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return time.Time{}, false, fmt.Errorf("cron expression must have 5 fields")
	}
	min := parts[0]
	base := now.Truncate(time.Minute).Add(time.Minute)
	if min == "*" {
		return base, true, nil
	}
	if strings.HasPrefix(min, "*/") {
		n, err := strconv.Atoi(strings.TrimPrefix(min, "*/"))
		if err != nil || n <= 0 {
			return time.Time{}, false, fmt.Errorf("invalid cron step")
		}
		for i := 0; i < 60; i++ {
			cand := base.Add(time.Duration(i) * time.Minute)
			if cand.Minute()%n == 0 {
				return cand, true, nil
			}
		}
		return time.Time{}, false, fmt.Errorf("no cron match in hour window")
	}
	m, err := strconv.Atoi(min)
	if err != nil || m < 0 || m > 59 {
		return time.Time{}, false, fmt.Errorf("invalid cron minute")
	}
	cand := time.Date(base.Year(), base.Month(), base.Day(), base.Hour(), m, 0, 0, base.Location())
	if !cand.After(now) {
		cand = cand.Add(time.Hour)
	}
	return cand, true, nil
}
