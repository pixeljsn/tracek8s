package metrics

import "testing"

func TestRecorder(t *testing.T) {
	var r Recorder
	r.StartRun()
	r.EndRun(true)
	r.StartRun()
	r.EndRun(false)
	r.Rollback()
	s := r.Snapshot()
	if s.ActiveRuns != 0 || s.SucceededRun != 1 || s.FailedRun != 1 || s.Rollbacks != 1 {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
}
