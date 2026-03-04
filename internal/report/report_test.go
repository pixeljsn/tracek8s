package report

import (
	"strings"
	"testing"
	"time"

	"github.com/example/tracek8s/api/v1alpha1"
)

func TestReportFormats(t *testing.T) {
	now := time.Now().UTC()
	exp := v1alpha1.ChaosExperiment{
		ObjectMeta: v1alpha1.ObjectMeta{Name: "exp"},
		Spec:       v1alpha1.ChaosExperimentSpec{Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill}}},
		Status:     v1alpha1.ChaosExperimentStatus{Phase: v1alpha1.PhaseCompleted, StartTime: &now, EndTime: &now},
	}
	r := FromExperiment(exp)
	js, err := r.JSON()
	if err != nil || !strings.Contains(string(js), "\"experiment\": \"exp\"") {
		t.Fatalf("invalid json: err=%v body=%s", err, string(js))
	}
	md := r.Markdown()
	if !strings.Contains(md, "Chaos Run Report") {
		t.Fatalf("invalid markdown: %s", md)
	}
}
