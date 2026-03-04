package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/example/tracek8s/api/v1alpha1"
)

type RunReport struct {
	Experiment string    `json:"experiment"`
	Phase      string    `json:"phase"`
	StartTime  time.Time `json:"startTime,omitempty"`
	EndTime    time.Time `json:"endTime,omitempty"`
	Faults     []string  `json:"faults"`
	Error      string    `json:"error,omitempty"`
}

func FromExperiment(exp v1alpha1.ChaosExperiment) RunReport {
	faults := make([]string, 0, len(exp.Spec.Faults))
	for _, f := range exp.Spec.Faults {
		faults = append(faults, string(f.Type))
	}
	r := RunReport{Experiment: exp.ObjectMeta.Name, Phase: string(exp.Status.Phase), Faults: faults, Error: exp.Status.LastError}
	if exp.Status.StartTime != nil {
		r.StartTime = *exp.Status.StartTime
	}
	if exp.Status.EndTime != nil {
		r.EndTime = *exp.Status.EndTime
	}
	return r
}

func (r RunReport) JSON() ([]byte, error) { return json.MarshalIndent(r, "", "  ") }

func (r RunReport) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Chaos Run Report\n\n")
	fmt.Fprintf(&b, "- Experiment: `%s`\n", r.Experiment)
	fmt.Fprintf(&b, "- Phase: `%s`\n", r.Phase)
	if !r.StartTime.IsZero() {
		fmt.Fprintf(&b, "- Start: `%s`\n", r.StartTime.Format(time.RFC3339))
	}
	if !r.EndTime.IsZero() {
		fmt.Fprintf(&b, "- End: `%s`\n", r.EndTime.Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "- Faults: `%s`\n", strings.Join(r.Faults, ","))
	if r.Error != "" {
		fmt.Fprintf(&b, "- Error: `%s`\n", r.Error)
	}
	return b.String()
}
