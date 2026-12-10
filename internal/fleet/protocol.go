package fleet

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"mpn/internal/audit"
	"mpn/internal/ctl"
	"mpn/internal/monitor"
)

// ProtocolVersion is the version of the messages between hub and agent. A side that does not know a version refuses the
// connection, and says which versions it knows.
const ProtocolVersion = 1

// MaxFrame is the largest message either side reads. A request of the root helper is at most 160 KB of JSON; the rest is room for
// the envelope and base64.
const MaxFrame = 256 << 10

// Message types.
const (
	TypeHello    = "hello"         // agent → hub, first: version, machine, what the machine allows
	TypeWelcome  = "welcome"       // hub → agent: the hello was accepted
	TypeRequest  = "op.request"    // hub → agent: one request of the root helper, plain or signed
	TypeRead     = "op.read"       // hub → agent: one read of the root helper; no job, no journal, answered by op.result
	TypeMetrics  = "metrics.batch" // agent → hub: samples of the machine since the last batch
	TypeAccepted = "op.accepted"   // agent → hub: the job is in the journal
	TypeResult   = "op.result"     // agent → hub: the answer of the root helper
	TypeNonce    = "nonce.request" // hub → agent: hand out a nonce for an approval
	TypeNonceAns = "nonce.result"  // agent → hub
	TypeQuery    = "job.query"     // hub → agent: what became of a job
	TypeStatus   = "job.status"    // agent → hub
	TypePing     = "ping"
	TypePong     = "pong"
	TypeError    = "error"
)

// Envelope is every message. ID is the id of this message; a reply carries the ID of what it answers in Reply.
type Envelope struct {
	V     int    `json:"v"`
	Type  string `json:"type"`
	ID    string `json:"id"`
	Reply string `json:"reply,omitempty"`
	Job   string `json:"job,omitempty"`
	// TTLms is how long a request may wait before it starts, counted by the agent from when it arrives, so neither side's clock
	// matters.
	TTLms int64 `json:"ttl_ms,omitempty"`

	Hello   *Hello        `json:"hello,omitempty"`
	Req     *ctl.Request  `json:"req,omitempty"`
	Signed  *ctl.Signed   `json:"signed,omitempty"`
	Result  *ctl.Response `json:"result,omitempty"`
	Nonce   string        `json:"nonce,omitempty"`
	State   string        `json:"state,omitempty"` // job.status
	Error   string        `json:"error,omitempty"`
	Metrics *Metrics      `json:"metrics,omitempty"`
}

// Metrics is a batch of samples of the machine and what it says about itself at the time (monitor.Collector on the agent).
type Metrics struct {
	Samples   []monitor.Sample `json:"samples"`
	Machine   monitor.Machine  `json:"machine"`
	Disks     []DiskUse        `json:"disks,omitempty"`
	UptimeSec int64            `json:"uptime"`
}

// DiskUse is one filesystem in a batch.
type DiskUse struct {
	Mount   string  `json:"mount"`
	UsedGB  float64 `json:"used_gb"`
	TotalGB float64 `json:"total_gb"`
}

// MaxBatch is the most samples in one batch, so a batch stays far below MaxFrame (a sample is about 90 bytes of JSON).
const MaxBatch = 1000

// Hello is what an agent says about itself. The machine id is not in it: the hub takes it from the certificate.
type Hello struct {
	Protocol []int        `json:"protocol"`
	Version  string       `json:"version"` // of mpn
	OS       string       `json:"os"`
	Arch     string       `json:"arch"`
	Ops      []ctl.OpInfo `json:"ops"`
}

// MaxTTL bounds how long a request may wait.
const MaxTTL = 30 * time.Minute

// Check refuses an envelope that is not well formed. It does not check what a request asks for; the root helper does that.
func (e *Envelope) Check() error {
	if e.V != ProtocolVersion {
		return fmt.Errorf("protocol version %d is not known", e.V)
	}
	if !idRe.MatchString(e.ID) || (e.Reply != "" && !idRe.MatchString(e.Reply)) {
		return errors.New("invalid message id")
	}
	if err := audit.ValidJob(e.Job); err != nil {
		return err
	}
	if e.TTLms < 0 || time.Duration(e.TTLms)*time.Millisecond > MaxTTL {
		return errors.New("the time to live is out of range")
	}
	switch e.Type {
	case TypeRequest:
		if e.Job == "" || (e.Req == nil) == (e.Signed == nil) {
			return errors.New("a request has a job and either a plain or a signed request")
		}
		if e.Req != nil && (e.Req.Signed != nil || e.Req.Job != "" && e.Req.Job != e.Job) {
			return errors.New("a plain request carries no signature and no other job")
		}
		if e.Signed != nil && e.Signed.Job != e.Job {
			return errors.New("the signed job differs from the job of the message")
		}
	case TypeRead:
		// A read runs without the journal, so it must be a read: the agent checks it again (ctl.IsWrite) before it asks the helper.
		if e.Job != "" || e.Req == nil || e.Signed != nil || e.Req.Signed != nil || e.Req.Job != "" || ctl.IsWrite(e.Req.Op) {
			return errors.New("a read carries one plain request that changes nothing, and no job")
		}
	case TypeMetrics:
		if e.Metrics == nil || len(e.Metrics.Samples) > MaxBatch || len(e.Metrics.Disks) > 64 {
			return errors.New("a batch of metrics is missing or too large")
		}
	case TypeResult:
		if e.Job == "" && e.Reply == "" {
			return errors.New("a result answers a job or a read")
		}
	case TypeQuery, TypeAccepted, TypeStatus:
		if e.Job == "" {
			return errors.New("the message needs a job")
		}
	case TypeHello:
		if e.Hello == nil {
			return errors.New("hello without content")
		}
	case TypeWelcome, TypeNonce, TypeNonceAns, TypePing, TypePong, TypeError:
	default:
		return fmt.Errorf("unknown message type %q", e.Type)
	}
	return nil
}

// Marshal writes an envelope, refusing one over MaxFrame.
func Marshal(e Envelope) ([]byte, error) {
	e.V = ProtocolVersion
	b, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	if len(b) > MaxFrame {
		return nil, errors.New("the message is too large")
	}
	return b, nil
}

// Unmarshal reads and checks an envelope. Unknown fields are refused, as the root helper refuses them.
func Unmarshal(b []byte) (Envelope, error) {
	if len(b) > MaxFrame {
		return Envelope{}, errors.New("the message is too large")
	}
	var e Envelope
	dec := json.NewDecoder(bytesReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return Envelope{}, errors.New("the message is not valid")
	}
	return e, e.Check()
}
