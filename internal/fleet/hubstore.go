package fleet

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"mpn/internal/ctl"
	"mpn/internal/monitor"
	"mpn/internal/notify"

	_ "modernc.org/sqlite"
)

// HubStore is the database of the hub. It holds what the hub knows about its machines and its jobs; the machines themselves remain
// the truth about their websites, and nothing here is copied back to them.
type HubStore struct{ db *sql.DB }

var hubMigrations = []string{
	`CREATE TABLE nodes (
    id         TEXT PRIMARY KEY,
    label      TEXT NOT NULL,
    state      TEXT NOT NULL CHECK (state IN ('pending','active','revoked')),
    created_at INTEGER NOT NULL,
    last_seen  INTEGER NOT NULL DEFAULT 0,
    version    TEXT NOT NULL DEFAULT '',
    os         TEXT NOT NULL DEFAULT '',
    ops        TEXT NOT NULL DEFAULT ''
);
CREATE TABLE enrollments (
    hash        TEXT PRIMARY KEY,
    node        TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    expires_at  INTEGER NOT NULL,
    consumed_at INTEGER
);
CREATE TABLE node_certs (
    serial     TEXT PRIMARY KEY,
    node       TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL,
    revoked_at INTEGER
);
CREATE TABLE jobs (
    id          TEXT PRIMARY KEY,
    node        TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    op          TEXT NOT NULL,
    request     TEXT NOT NULL,
    state       TEXT NOT NULL,
    signed_by   TEXT NOT NULL DEFAULT '',
    created_at  INTEGER NOT NULL,
    updated_at  INTEGER NOT NULL,
    result      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX jobs_node ON jobs(node, created_at);
CREATE TABLE approval_keys (
    key_id     TEXT PRIMARY KEY,
    role       TEXT NOT NULL CHECK (role IN ('owner','recovery')),
    pub        TEXT NOT NULL,
    sealed     TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);`,
	// The measurements of the machines. Each sample is kept as it came (res 0) for a day, and added into buckets of 5 minutes (res
	// 300, a week) and of an hour (res 3600, 30 days). A bucket keeps sums and a count, so the average is exact however many batches
	// fill it; a sample sent twice is kept once and counted once.
	`CREATE TABLE metrics (
    node   TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    res    INTEGER NOT NULL,
    t      INTEGER NOT NULL,
    n      INTEGER NOT NULL,
    cpu    REAL NOT NULL, load REAL NOT NULL, mem REAL NOT NULL, swap REAL NOT NULL, rx REAL NOT NULL, tx REAL NOT NULL,
    PRIMARY KEY (node, res, t)
) WITHOUT ROWID;
ALTER TABLE nodes ADD COLUMN machine TEXT NOT NULL DEFAULT '';
ALTER TABLE nodes ADD COLUMN metrics_at INTEGER NOT NULL DEFAULT 0;
CREATE INDEX jobs_state ON jobs(state);`,
}

// OpenHubStore opens the database of the hub; only its account reads it.
func OpenHubStore(path string) (*HubStore, error) {
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		f.Close()
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &HubStore{db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *HubStore) Close() error { return s.db.Close() }

func (s *HubStore) migrate() error {
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > len(hubMigrations) {
		return fmt.Errorf("the hub database is version %d, newer than this program knows (%d)", v, len(hubMigrations))
	}
	for i := v; i < len(hubMigrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(hubMigrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migrating the hub database to version %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// EnrollValid is how long a join code works.
const EnrollValid = 10 * time.Minute

// NewEnrollment records a machine that is about to join and returns the secret of its join code. Only the hash is kept.
func (s *HubStore) NewEnrollment(label string, now time.Time) (node, secret string, err error) {
	if err := notify.ValidName(label); err != nil {
		return "", "", err
	}
	node, secret = NewID(), notify.Token()
	tx, err := s.db.Begin()
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO nodes (id, label, state, created_at) VALUES (?, ?, 'pending', ?)`, node, label, now.Unix()); err != nil {
		return "", "", err
	}
	if _, err := tx.Exec(`INSERT INTO enrollments (hash, node, expires_at) VALUES (?, ?, ?)`, notify.Hash(secret), node, now.Add(EnrollValid).Unix()); err != nil {
		return "", "", err
	}
	return node, secret, tx.Commit()
}

// ErrEnrollment is every reason a join is refused: an unknown, used or expired secret, or a secret for another machine.
var ErrEnrollment = errors.New("the join code is not valid, was used, or expired")

// ConsumeEnrollment uses a secret up, at most once, and returns the machine it was made for. The update and the check are one
// statement, so two requests with the same secret cannot both pass.
func (s *HubStore) ConsumeEnrollment(secret, node string, now time.Time) error {
	res, err := s.db.Exec(`UPDATE enrollments SET consumed_at = ? WHERE hash = ? AND node = ? AND consumed_at IS NULL AND expires_at > ?`,
		now.Unix(), notify.Hash(secret), node, now.Unix())
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrEnrollment
	}
	return nil
}

// AddCert records a certificate issued to a machine.
func (s *HubStore) AddCert(serial, node string, expires time.Time) error {
	_, err := s.db.Exec(`INSERT INTO node_certs (serial, node, expires_at) VALUES (?, ?, ?)`, serial, node, expires.Unix())
	return err
}

// Revoked says whether a certificate may no longer connect: revoked, unknown to the hub, or of a machine that was revoked.
func (s *HubStore) Revoked(serial string) bool {
	var revokedAt sql.NullInt64
	var state string
	err := s.db.QueryRow(`SELECT c.revoked_at, n.state FROM node_certs c JOIN nodes n ON n.id = c.node WHERE c.serial = ?`, serial).Scan(&revokedAt, &state)
	return err != nil || revokedAt.Valid || state == "revoked"
}

// SetNodeState makes a machine active or revoked. Revoking also revokes all its certificates.
func (s *HubStore) SetNodeState(node, state string, now time.Time) error {
	if state != "active" && state != "revoked" {
		return fmt.Errorf("unknown state %q", state)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE nodes SET state = ? WHERE id = ? AND state != 'revoked'`, state, node)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("no such machine, or it was revoked")
	}
	if state == "revoked" {
		if _, err := tx.Exec(`UPDATE node_certs SET revoked_at = ? WHERE node = ? AND revoked_at IS NULL`, now.Unix(), node); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Node is a machine as the hub knows it.
type Node struct {
	ID, Label, State, Version, OS string
	CreatedAt, LastSeen           int64
}

// Nodes lists the machines.
func (s *HubStore) Nodes() ([]Node, error) {
	rows, err := s.db.Query(`SELECT id, label, state, version, os, created_at, last_seen FROM nodes ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Node
	for rows.Next() {
		var n Node
		if err := rows.Scan(&n.ID, &n.Label, &n.State, &n.Version, &n.OS, &n.CreatedAt, &n.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// GetNode reads one machine.
func (s *HubStore) GetNode(id string) (Node, error) {
	var n Node
	err := s.db.QueryRow(`SELECT id, label, state, version, os, created_at, last_seen FROM nodes WHERE id = ?`, id).
		Scan(&n.ID, &n.Label, &n.State, &n.Version, &n.OS, &n.CreatedAt, &n.LastSeen)
	return n, err
}

// Seen records a hello or a heartbeat of an active machine.
func (s *HubStore) Seen(node, version, os, ops string, now time.Time) error {
	_, err := s.db.Exec(`UPDATE nodes SET last_seen = ?, version = ?, os = ?, ops = ? WHERE id = ? AND state = 'active'`, now.Unix(), version, os, ops, node)
	return err
}

// NodeOps returns the operations a machine said it knows in its last hello, with what each one needs there (a policy mode).
func (s *HubStore) NodeOps(node string) ([]ctl.OpInfo, error) {
	var raw string
	if err := s.db.QueryRow(`SELECT ops FROM nodes WHERE id = ?`, node).Scan(&raw); err != nil {
		return nil, err
	}
	var out []ctl.OpInfo
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Job is a job as the hub keeps it. Request is the request with its secrets taken out (see Redact); the request as sent lives
// only in memory until the machine has it.
type Job struct {
	ID, Node, Op, Request, State, SignedBy, Result string
	CreatedAt, UpdatedAt                           int64
}

// AddJob records a new job, queued.
func (s *HubStore) AddJob(j Job, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO jobs (id, node, op, request, state, signed_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		j.ID, j.Node, j.Op, j.Request, JobQueued, j.SignedBy, now.Unix(), now.Unix())
	return err
}

// MoveJob changes the state of a job if the change is allowed from the state it is in.
func (s *HubStore) MoveJob(id, to, result string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var from string
	if err := tx.QueryRow(`SELECT state FROM jobs WHERE id = ?`, id).Scan(&from); err != nil {
		return err
	}
	if err := Move(from, to); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE jobs SET state = ?, result = CASE WHEN ? = '' THEN result ELSE ? END, updated_at = ? WHERE id = ?`, to, result, result, now.Unix(), id); err != nil {
		return err
	}
	return tx.Commit()
}

// GetJob reads one job.
func (s *HubStore) GetJob(id string) (Job, error) {
	var j Job
	err := s.db.QueryRow(`SELECT id, node, op, request, state, signed_by, result, created_at, updated_at FROM jobs WHERE id = ?`, id).
		Scan(&j.ID, &j.Node, &j.Op, &j.Request, &j.State, &j.SignedBy, &j.Result, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

// Jobs lists the newest jobs, of one machine or of all when node is "".
func (s *HubStore) Jobs(node string, limit int) ([]Job, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id, node, op, request, state, signed_by, result, created_at, updated_at FROM jobs
WHERE ? = '' OR node = ? ORDER BY created_at DESC, rowid DESC LIMIT ?`, node, node, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.Node, &j.Op, &j.Request, &j.State, &j.SignedBy, &j.Result, &j.CreatedAt, &j.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// UnknownJobs are the jobs of a machine whose end the hub did not see, from the last week; the hub asks the machine about them.
func (s *HubStore) UnknownJobs(node string) ([]string, error) {
	rows, err := s.db.Query(`SELECT id FROM jobs WHERE node = ? AND state = ? AND created_at > ? ORDER BY created_at`,
		node, JobUnknown, time.Now().Add(-7*24*time.Hour).Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out, rows.Err()
}

// RecoverJobs runs when the hub starts: a job that was waiting to be sent was never sent (expired); one that was sent and not
// answered may have run (unknown), and is looked up when its machine connects.
func (s *HubStore) RecoverJobs(now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE jobs SET state = ?, result = 'the hub stopped before it was sent', updated_at = ? WHERE state = ?`, JobExpired, now.Unix(), JobQueued); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE jobs SET state = ?, updated_at = ? WHERE state IN (?, ?)`, JobUnknown, now.Unix(), JobDispatched, JobAccepted); err != nil {
		return err
	}
	return tx.Commit()
}

// Retention of the measurements, by resolution.
var metricsKeep = map[int64]time.Duration{0: 24 * time.Hour, 300: 7 * 24 * time.Hour, 3600: 30 * 24 * time.Hour}

// AddMetrics stores a batch of a machine: its samples, and what it said about itself.
func (s *HubStore) AddMetrics(node string, m *Metrics, now time.Time) error {
	if m == nil {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	raw, err := tx.Prepare(`INSERT INTO metrics (node, res, t, n, cpu, load, mem, swap, rx, tx) VALUES (?, 0, ?, 1, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	defer raw.Close()
	bucket, err := tx.Prepare(`INSERT INTO metrics (node, res, t, n, cpu, load, mem, swap, rx, tx) VALUES (?, ?, ?, 1, ?, ?, ?, ?, ?, ?)
ON CONFLICT (node, res, t) DO UPDATE SET n = n + 1, cpu = cpu + excluded.cpu, load = load + excluded.load, mem = mem + excluded.mem,
swap = swap + excluded.swap, rx = rx + excluded.rx, tx = tx + excluded.tx`)
	if err != nil {
		return err
	}
	defer bucket.Close()
	future := now.Add(10 * time.Minute).Unix() // a machine whose clock is far ahead must not fill the charts of the days to come
	for _, x := range m.Samples {
		if x.T <= 0 || x.T > future || !finite(x.CPU, x.Load, x.MemMB, x.SwapMB, x.Rx, x.Tx) {
			continue
		}
		res, err := raw.Exec(node, x.T, x.CPU, x.Load, x.MemMB, x.SwapMB, x.Rx, x.Tx)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue // sent before
		}
		for _, r := range []int64{300, 3600} {
			if _, err := bucket.Exec(node, r, x.T-x.T%r, x.CPU, x.Load, x.MemMB, x.SwapMB, x.Rx, x.Tx); err != nil {
				return err
			}
		}
	}
	info, _ := json.Marshal(struct {
		Machine monitor.Machine `json:"machine"`
		Disks   []DiskUse       `json:"disks"`
		Uptime  int64           `json:"uptime"`
	}{m.Machine, m.Disks, m.UptimeSec})
	if _, err := tx.Exec(`UPDATE nodes SET machine = ?, metrics_at = ? WHERE id = ?`, string(info), now.Unix(), node); err != nil {
		return err
	}
	for r, keep := range metricsKeep {
		if _, err := tx.Exec(`DELETE FROM metrics WHERE node = ? AND res = ? AND t < ?`, node, r, now.Add(-keep).Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func finite(v ...float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) || x < 0 {
			return false
		}
	}
	return true
}

// MachineInfo is what a machine said about itself in its last batch.
type MachineInfo struct {
	Machine monitor.Machine `json:"machine"`
	Disks   []DiskUse       `json:"disks"`
	Uptime  int64           `json:"uptime"`
	At      int64           `json:"-"` // when the hub got it; 0 when never
}

// Info reads what a machine last said about itself.
func (s *HubStore) Info(node string) (MachineInfo, error) {
	var raw string
	var at int64
	if err := s.db.QueryRow(`SELECT machine, metrics_at FROM nodes WHERE id = ?`, node).Scan(&raw, &at); err != nil {
		return MachineInfo{}, err
	}
	var mi MachineInfo
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &mi)
	}
	mi.At = at
	return mi, nil
}

// Metrics returns the samples of a machine between from and to, oldest first, in the finest resolution that is kept that far back.
func (s *HubStore) Metrics(node string, from, to time.Time, now time.Time) ([]monitor.Sample, error) {
	var res int64
	switch age := now.Sub(from); {
	case age <= metricsKeep[0]:
		res = 0
	case age <= metricsKeep[300]:
		res = 300
	default:
		res = 3600
	}
	rows, err := s.db.Query(`SELECT t, n, cpu, load, mem, swap, rx, tx FROM metrics WHERE node = ? AND res = ? AND t >= ? AND t <= ? ORDER BY t`,
		node, res, from.Unix()-res, to.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []monitor.Sample
	for rows.Next() {
		var x monitor.Sample
		var n float64
		if err := rows.Scan(&x.T, &n, &x.CPU, &x.Load, &x.MemMB, &x.SwapMB, &x.Rx, &x.Tx); err != nil {
			return nil, err
		}
		if n > 1 {
			x.CPU, x.Load, x.MemMB, x.SwapMB, x.Rx, x.Tx = x.CPU/n, x.Load/n, x.MemMB/n, x.SwapMB/n, x.Rx/n, x.Tx/n
		}
		if res > 0 {
			x.T += res / 2 // the middle of the bucket
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// AddApprovalKey records an approval key of the owner: the public half, and the private half sealed with the passphrase.
func (s *HubStore) AddApprovalKey(keyID, role, pub, sealed string, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO approval_keys (key_id, role, pub, sealed, created_at) VALUES (?, ?, ?, ?, ?)`, keyID, role, pub, sealed, now.Unix())
	return err
}

// ApprovalKeys returns the public keys a new machine is given, owner first.
func (s *HubStore) ApprovalKeys() (owner string, recovery string, err error) {
	rows, err := s.db.Query(`SELECT role, pub FROM approval_keys ORDER BY created_at`)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	for rows.Next() {
		var role, pub string
		if err := rows.Scan(&role, &pub); err != nil {
			return "", "", err
		}
		switch role {
		case "owner":
			owner = pub
		case "recovery":
			recovery = pub
		}
	}
	if owner == "" {
		return "", "", errors.New("the hub has no approval key yet; run mpn fleet hub keys")
	}
	return owner, recovery, rows.Err()
}

// SealedOwnerKey returns the sealed private half of the owner key.
func (s *HubStore) SealedOwnerKey() (string, error) {
	var sealed string
	err := s.db.QueryRow(`SELECT sealed FROM approval_keys WHERE role = 'owner' ORDER BY created_at DESC LIMIT 1`).Scan(&sealed)
	return sealed, err
}
