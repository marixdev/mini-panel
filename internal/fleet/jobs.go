package fleet

import "fmt"

// Job states, as the hub keeps them. A job that was sent and not answered is unknown, never failed: the operation may have run. It
// is never sent again by itself; the agent's journal and the activity log of the machine say what became of it.
const (
	JobQueued     = "queued"
	JobDispatched = "dispatched"
	JobAccepted   = "accepted"
	JobSucceeded  = "succeeded"
	JobFailed     = "failed"
	JobUnknown    = "unknown"
	JobExpired    = "expired"
	JobCancelled  = "cancelled"
	JobRejected   = "rejected"
)

var jobMoves = map[string][]string{
	JobQueued:     {JobDispatched, JobExpired, JobCancelled},
	JobDispatched: {JobAccepted, JobRejected, JobUnknown, JobExpired, JobCancelled},
	// The agent accepts a job into its journal before the root helper sees it; the helper may still refuse it (policy, approval).
	JobAccepted: {JobSucceeded, JobFailed, JobUnknown, JobRejected},
	JobUnknown:  {JobSucceeded, JobFailed}, // once the journal or the log tells
}

// Final says whether a job can no longer change. Unknown is not final: a later look at the machine may settle it.
func Final(state string) bool { _, moves := jobMoves[state]; return !moves && state != "" }

// Move checks a change of state.
func Move(from, to string) error {
	for _, s := range jobMoves[from] {
		if s == to {
			return nil
		}
	}
	return fmt.Errorf("a job cannot go from %s to %s", from, to)
}
