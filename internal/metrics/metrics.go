package metrics

import "sync/atomic"

// Snapshot captures current counters.
type Snapshot struct {
	ActiveRuns   int64
	SucceededRun int64
	FailedRun    int64
	Rollbacks    int64
}

type Recorder struct {
	activeRuns   atomic.Int64
	succeededRun atomic.Int64
	failedRun    atomic.Int64
	rollbacks    atomic.Int64
}

func (r *Recorder) StartRun()              { r.activeRuns.Add(1) }
func (r *Recorder) EndRun(success bool) {
	r.activeRuns.Add(-1)
	if success { r.succeededRun.Add(1) } else { r.failedRun.Add(1) }
}
func (r *Recorder) Rollback()              { r.rollbacks.Add(1) }
func (r *Recorder) Snapshot() Snapshot {
	return Snapshot{ActiveRuns: r.activeRuns.Load(), SucceededRun: r.succeededRun.Load(), FailedRun: r.failedRun.Load(), Rollbacks: r.rollbacks.Load()}
}
