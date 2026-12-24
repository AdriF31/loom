package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	PackID      string    `json:"pack_id"`
	Description string    `json:"description"`
	Goal        string    `json:"goal"`
	Autonomy    string    `json:"autonomy"`
	DirPath     string    `json:"dir_path"`
	VaultPath   string    `json:"vault_path"`
	CreatedAt   time.Time `json:"created_at"`
}

type Mission struct {
	ID            string    `json:"id"`
	ProjectID     string    `json:"project_id,omitempty"`
	Title         string    `json:"title"`
	PackID        string    `json:"pack_id"`
	Goal          string    `json:"goal"`
	Autonomy      string    `json:"autonomy"`
	Status        string    `json:"status"`
	WorkspacePath string    `json:"workspace_path"`
	VaultPath     string    `json:"vault_path"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Task struct {
	ID            string    `json:"id"`
	MissionID     string    `json:"mission_id"`
	NodeID        string    `json:"node_id"`
	Role          string    `json:"role"`
	Kind          string    `json:"kind"` // agent | gate | checkpoint
	Tier          string    `json:"tier"`
	Status        string    `json:"status"` // pending | ready | running | waiting_human | done | failed | skipped
	AttemptCount  int       `json:"attempt_count"`
	WorktreePath  string    `json:"worktree_path,omitempty"`
	ArtifactPaths []string  `json:"artifact_paths,omitempty"`
	LastError     string    `json:"last_error,omitempty"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Edge struct {
	MissionID string `json:"mission_id"`
	FromNode  string `json:"from_node"`
	ToNode    string `json:"to_node"`
	Condition string `json:"condition,omitempty"`
}

type Session struct {
	ID           string    `json:"id"`
	MissionID    string    `json:"mission_id"`
	Role         string    `json:"role"`
	RunnerKind   string    `json:"runner_kind"`
	CLISessionID string    `json:"cli_session_id"`
	TurnCount    int       `json:"turn_count"`
	Status       string    `json:"status"` // active | rotated
	LastUsedAt   time.Time `json:"last_used_at"`
}

type Run struct {
	ID           string    `json:"id"`
	MissionID    string    `json:"mission_id"`
	TaskID       string    `json:"task_id"`
	SessionID    string    `json:"session_id,omitempty"`
	RunnerKind   string    `json:"runner_kind"`
	ModelTier    string    `json:"model_tier"`
	Resumed      bool      `json:"resumed"`
	PacketBytes  int       `json:"packet_bytes"`
	EstTokensIn  int       `json:"est_tokens_in"`
	EstTokensOut int       `json:"est_tokens_out"`
	DurationMS   int64     `json:"duration_ms"`
	ExitCode     int       `json:"exit_code"`
	Status       string    `json:"status"` // ok | failed
	SkillsUsed   []string  `json:"skills_used,omitempty"`
	Summary      string    `json:"summary,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Event struct {
	ID        int64           `json:"id"`
	MissionID string          `json:"mission_id"`
	TaskID    string          `json:"task_id,omitempty"`
	RunID     string          `json:"run_id,omitempty"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

type Escalation struct {
	ID         string     `json:"id"`
	MissionID  string     `json:"mission_id"`
	TaskID     string     `json:"task_id"`
	Code       string     `json:"code"`
	Prompt     string     `json:"prompt"`
	Options    []string   `json:"options,omitempty"`
	Status     string     `json:"status"` // open | resolved
	Resolution string     `json:"resolution,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

type AgentQuestion struct {
	ID         string     `json:"id"`
	MissionID  string     `json:"mission_id"`
	TaskID     string     `json:"task_id"`
	FromRole   string     `json:"from_role"`
	ToRole     string     `json:"to_role"`
	Question   string     `json:"question"`
	Options    []string   `json:"options,omitempty"`
	Answer     string     `json:"answer,omitempty"`
	Status     string     `json:"status"` // open | answered
	CreatedAt  time.Time  `json:"created_at"`
	AnsweredAt *time.Time `json:"answered_at,omitempty"`
}

type NoteIndex struct {
	Path      string    `json:"path"`
	NoteID    string    `json:"note_id"`
	Type      string    `json:"type"`
	MissionID string    `json:"mission_id,omitempty"`
	Status    string    `json:"status,omitempty"`
	Summary   string    `json:"summary"`
	Links     []string  `json:"links,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	ModTime   time.Time `json:"mtime"`
}

type EfficiencyStats struct {
	TotalRuns        int     `json:"total_runs"`
	ResumedRuns      int     `json:"resumed_runs"`
	RuleTransitions  int     `json:"rule_transitions"`
	CLITransitions   int     `json:"cli_transitions"`
	MedianPacketByte int     `json:"median_packet_bytes"`
	ZeroTokenRatio   float64 `json:"zero_token_ratio"`
	SessionReuseRate float64 `json:"session_reuse_rate"`
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS projects (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	slug TEXT NOT NULL UNIQUE,
	pack_id TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	goal TEXT NOT NULL DEFAULT '',
	autonomy TEXT NOT NULL DEFAULT 'smart-intake',
	dir_path TEXT NOT NULL,
	vault_path TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS missions (
	id TEXT PRIMARY KEY,
	project_id TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	pack_id TEXT NOT NULL,
	goal TEXT NOT NULL,
	autonomy TEXT NOT NULL,
	status TEXT NOT NULL,
	workspace_path TEXT NOT NULL,
	vault_path TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tasks (
	id TEXT PRIMARY KEY,
	mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	node_id TEXT NOT NULL,
	role TEXT NOT NULL,
	kind TEXT NOT NULL,
	tier TEXT NOT NULL,
	status TEXT NOT NULL,
	attempt_count INTEGER NOT NULL DEFAULT 0,
	worktree_path TEXT NOT NULL DEFAULT '',
	artifact_paths_json TEXT NOT NULL DEFAULT '[]',
	last_error TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	UNIQUE(mission_id, node_id)
);

CREATE TABLE IF NOT EXISTS edges (
	mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	from_node TEXT NOT NULL,
	to_node TEXT NOT NULL,
	condition TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (mission_id, from_node, to_node)
);

CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	role TEXT NOT NULL,
	runner_kind TEXT NOT NULL,
	cli_session_id TEXT NOT NULL,
	turn_count INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL,
	last_used_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS runs (
	id TEXT PRIMARY KEY,
	mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
	session_id TEXT NOT NULL DEFAULT '',
	runner_kind TEXT NOT NULL,
	model_tier TEXT NOT NULL,
	resumed INTEGER NOT NULL DEFAULT 0,
	packet_bytes INTEGER NOT NULL DEFAULT 0,
	est_tokens_in INTEGER NOT NULL DEFAULT 0,
	est_tokens_out INTEGER NOT NULL DEFAULT 0,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	exit_code INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL,
	skills_used_json TEXT NOT NULL DEFAULT '[]',
	summary TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	mission_id TEXT NOT NULL,
	task_id TEXT NOT NULL DEFAULT '',
	run_id TEXT NOT NULL DEFAULT '',
	kind TEXT NOT NULL,
	payload_json TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS escalations (
	id TEXT PRIMARY KEY,
	mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
	code TEXT NOT NULL,
	prompt TEXT NOT NULL,
	options_json TEXT NOT NULL DEFAULT '[]',
	status TEXT NOT NULL,
	resolution TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	resolved_at TEXT
);

CREATE TABLE IF NOT EXISTS agent_questions (
	id TEXT PRIMARY KEY,
	mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
	task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
	from_role TEXT NOT NULL,
	to_role TEXT NOT NULL,
	question TEXT NOT NULL,
	options_json TEXT NOT NULL DEFAULT '[]',
	answer TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	created_at TEXT NOT NULL,
	answered_at TEXT
);

CREATE TABLE IF NOT EXISTS notes_index (
	path TEXT PRIMARY KEY,
	note_id TEXT NOT NULL,
	type TEXT NOT NULL DEFAULT '',
	mission_id TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	links_json TEXT NOT NULL DEFAULT '[]',
	tags_json TEXT NOT NULL DEFAULT '[]',
	mtime TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_mission ON tasks(mission_id);
CREATE INDEX IF NOT EXISTS idx_events_mission ON events(mission_id, id);
CREATE INDEX IF NOT EXISTS idx_notes_id ON notes_index(note_id);
CREATE INDEX IF NOT EXISTS idx_notes_mission ON notes_index(mission_id);
`

func Open(ctx context.Context, dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	for _, pragma := range []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("sqlite pragma %q: %w", pragma, err)
		}
	}
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate schema: %w", err)
	}
	// Idempotent column additions for existing DBs.
	_, _ = db.ExecContext(ctx, `ALTER TABLE missions ADD COLUMN project_id TEXT NOT NULL DEFAULT ''`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE projects ADD COLUMN autonomy TEXT NOT NULL DEFAULT 'smart-intake'`)
	return &Store{db: db}, nil
}

func (s *Store) CreateProject(ctx context.Context, p Project) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	aut := p.Autonomy
	if aut == "" {
		aut = "smart-intake"
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO projects (id, name, slug, pack_id, description, goal, autonomy, dir_path, vault_path, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.Slug, p.PackID, p.Description, p.Goal, aut, p.DirPath, p.VaultPath, now,
	)
	if err != nil {
		return fmt.Errorf("insert project %s: %w", p.Slug, err)
	}
	return nil
}

func (s *Store) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, slug, pack_id, description, goal, autonomy, dir_path, vault_path, created_at
		 FROM projects ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var out []Project
	for rows.Next() {
		var p Project
		var created string
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.PackID, &p.Description, &p.Goal, &p.Autonomy, &p.DirPath, &p.VaultPath, &created); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProject(ctx context.Context, id string) (Project, error) {
	var p Project
	var created string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, slug, pack_id, description, goal, autonomy, dir_path, vault_path, created_at
		 FROM projects WHERE id = ?`, id,
	).Scan(&p.ID, &p.Name, &p.Slug, &p.PackID, &p.Description, &p.Goal, &p.Autonomy, &p.DirPath, &p.VaultPath, &created)
	if err != nil {
		return Project{}, fmt.Errorf("get project %s: %w", id, err)
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return p, nil
}

// DeleteProject removes the project, its missions (cascading tasks/runs/escalations), and its vault index rows.
func (s *Store) DeleteProject(ctx context.Context, id, vaultPath string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM events WHERE mission_id IN (SELECT id FROM missions WHERE project_id = ?)`, id); err != nil {
		return fmt.Errorf("delete project events: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM missions WHERE project_id = ?`, id); err != nil {
		return fmt.Errorf("delete project missions: %w", err)
	}
	if vaultPath != "" {
		prefix := filepath.Clean(vaultPath) + string(filepath.Separator) + "%"
		if _, err := tx.ExecContext(ctx, `DELETE FROM notes_index WHERE path LIKE ?`, prefix); err != nil {
			return fmt.Errorf("delete project notes index: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete project %s: %w", id, err)
	}
	return tx.Commit()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) CreateMissionWithGraph(ctx context.Context, m Mission, tasks []Task, edges []Edge) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO missions (id, project_id, title, pack_id, goal, autonomy, status, workspace_path, vault_path, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.ProjectID, m.Title, m.PackID, m.Goal, m.Autonomy, m.Status, m.WorkspacePath, m.VaultPath, now, now,
	); err != nil {
		return fmt.Errorf("insert mission %s: %w", m.ID, err)
	}
	for _, t := range tasks {
		artifacts, err := json.Marshal(t.ArtifactPaths)
		if err != nil {
			return fmt.Errorf("marshal artifacts for %s: %w", t.ID, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO tasks (id, mission_id, node_id, role, kind, tier, status, attempt_count, worktree_path, artifact_paths_json, last_error, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, m.ID, t.NodeID, t.Role, t.Kind, t.Tier, t.Status, t.AttemptCount, t.WorktreePath, string(artifacts), t.LastError, now,
		); err != nil {
			return fmt.Errorf("insert task %s: %w", t.ID, err)
		}
	}
	for _, e := range edges {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO edges (mission_id, from_node, to_node, condition) VALUES (?, ?, ?, ?)`,
			m.ID, e.FromNode, e.ToNode, e.Condition,
		); err != nil {
			return fmt.Errorf("insert edge %s->%s: %w", e.FromNode, e.ToNode, err)
		}
	}
	return tx.Commit()
}

func (s *Store) ListMissions(ctx context.Context) ([]Mission, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, project_id, title, pack_id, goal, autonomy, status, workspace_path, vault_path, created_at, updated_at
		 FROM missions ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list missions: %w", err)
	}
	defer rows.Close()

	var out []Mission
	for rows.Next() {
		var m Mission
		var created, updated string
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Title, &m.PackID, &m.Goal, &m.Autonomy, &m.Status, &m.WorkspacePath, &m.VaultPath, &created, &updated); err != nil {
			return nil, fmt.Errorf("scan mission: %w", err)
		}
		m.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		m.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMission(ctx context.Context, id string) (Mission, error) {
	var m Mission
	var created, updated string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, project_id, title, pack_id, goal, autonomy, status, workspace_path, vault_path, created_at, updated_at
		 FROM missions WHERE id = ?`, id,
	).Scan(&m.ID, &m.ProjectID, &m.Title, &m.PackID, &m.Goal, &m.Autonomy, &m.Status, &m.WorkspacePath, &m.VaultPath, &created, &updated)
	if err != nil {
		return Mission{}, fmt.Errorf("get mission %s: %w", id, err)
	}
	m.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	m.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	return m, nil
}

func (s *Store) UpdateMissionStatus(ctx context.Context, id, status string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `UPDATE missions SET status = ?, updated_at = ? WHERE id = ?`, status, now, id)
	return err
}

func (s *Store) ListTasks(ctx context.Context, missionID string) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, mission_id, node_id, role, kind, tier, status, attempt_count, worktree_path, artifact_paths_json, last_error, updated_at
		 FROM tasks WHERE mission_id = ? ORDER BY id ASC`, missionID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var out []Task
	for rows.Next() {
		var t Task
		var artJSON, updated string
		if err := rows.Scan(&t.ID, &t.MissionID, &t.NodeID, &t.Role, &t.Kind, &t.Tier, &t.Status, &t.AttemptCount, &t.WorktreePath, &artJSON, &t.LastError, &updated); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		_ = json.Unmarshal([]byte(artJSON), &t.ArtifactPaths)
		t.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) ListEdges(ctx context.Context, missionID string) ([]Edge, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT mission_id, from_node, to_node, condition FROM edges WHERE mission_id = ?`, missionID)
	if err != nil {
		return nil, fmt.Errorf("list edges: %w", err)
	}
	defer rows.Close()

	var out []Edge
	for rows.Next() {
		var e Edge
		if err := rows.Scan(&e.MissionID, &e.FromNode, &e.ToNode, &e.Condition); err != nil {
			return nil, fmt.Errorf("scan edge: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) UpdateTaskStatus(ctx context.Context, taskID, status, lastErr string, bumpAttempt bool) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if bumpAttempt {
		_, err := s.db.ExecContext(ctx,
			`UPDATE tasks SET status = ?, last_error = ?, attempt_count = attempt_count + 1, updated_at = ? WHERE id = ?`,
			status, lastErr, now, taskID)
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, last_error = ?, updated_at = ? WHERE id = ?`,
		status, lastErr, now, taskID)
	return err
}

// RecoverRunningTasks resets orphaned `running` tasks back to `pending` after a daemon restart.
func (s *Store) RecoverRunningTasks(ctx context.Context) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.ExecContext(ctx,
		`UPDATE tasks SET status = 'pending', updated_at = ? WHERE status = 'running'`,
		now,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) GetActiveSession(ctx context.Context, missionID, role, runnerKind string) (Session, bool, error) {
	var sess Session
	var last string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, mission_id, role, runner_kind, cli_session_id, turn_count, status, last_used_at
		 FROM sessions
		 WHERE mission_id = ? AND role = ? AND runner_kind = ? AND status = 'active'
		 ORDER BY last_used_at DESC LIMIT 1`,
		missionID, role, runnerKind,
	).Scan(&sess.ID, &sess.MissionID, &sess.Role, &sess.RunnerKind, &sess.CLISessionID, &sess.TurnCount, &sess.Status, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, fmt.Errorf("get active session: %w", err)
	}
	sess.LastUsedAt, _ = time.Parse(time.RFC3339Nano, last)
	return sess, true, nil
}

func (s *Store) SaveSession(ctx context.Context, sess Session) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (id, mission_id, role, runner_kind, cli_session_id, turn_count, status, last_used_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		   cli_session_id = excluded.cli_session_id,
		   turn_count = excluded.turn_count,
		   status = excluded.status,
		   last_used_at = excluded.last_used_at`,
		sess.ID, sess.MissionID, sess.Role, sess.RunnerKind, sess.CLISessionID, sess.TurnCount, sess.Status, now,
	)
	return err
}

func (s *Store) InsertRun(ctx context.Context, r Run) error {
	skills, err := json.Marshal(r.SkillsUsed)
	if err != nil {
		return fmt.Errorf("marshal skills: %w", err)
	}
	resumed := 0
	if r.Resumed {
		resumed = 1
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO runs (id, mission_id, task_id, session_id, runner_kind, model_tier, resumed, packet_bytes, est_tokens_in, est_tokens_out, duration_ms, exit_code, status, skills_used_json, summary, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.MissionID, r.TaskID, r.SessionID, r.RunnerKind, r.ModelTier, resumed, r.PacketBytes, r.EstTokensIn, r.EstTokensOut, r.DurationMS, r.ExitCode, r.Status, string(skills), r.Summary, now,
	)
	return err
}

func (s *Store) ListRuns(ctx context.Context, missionID string) ([]Run, error) {
	query := `SELECT id, mission_id, task_id, session_id, runner_kind, model_tier, resumed, packet_bytes, est_tokens_in, est_tokens_out, duration_ms, exit_code, status, skills_used_json, summary, created_at
			  FROM runs`
	var args []any
	if missionID != "" {
		query += ` WHERE mission_id = ?`
		args = append(args, missionID)
	}
	query += ` ORDER BY created_at DESC LIMIT 200`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	defer rows.Close()

	var out []Run
	for rows.Next() {
		var r Run
		var resumed int
		var skillsJSON, created string
		if err := rows.Scan(&r.ID, &r.MissionID, &r.TaskID, &r.SessionID, &r.RunnerKind, &r.ModelTier, &resumed, &r.PacketBytes, &r.EstTokensIn, &r.EstTokensOut, &r.DurationMS, &r.ExitCode, &r.Status, &skillsJSON, &r.Summary, &created); err != nil {
			return nil, fmt.Errorf("scan run: %w", err)
		}
		r.Resumed = resumed == 1
		_ = json.Unmarshal([]byte(skillsJSON), &r.SkillsUsed)
		r.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) AppendEvent(ctx context.Context, missionID, taskID, runID, kind string, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("marshal event payload: %w", err)
	}
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO events (mission_id, task_id, run_id, kind, payload_json, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		missionID, taskID, runID, kind, string(raw), now.Format(time.RFC3339Nano),
	)
	if err != nil {
		return Event{}, fmt.Errorf("insert event: %w", err)
	}
	id, _ := res.LastInsertId()
	return Event{
		ID:        id,
		MissionID: missionID,
		TaskID:    taskID,
		RunID:     runID,
		Kind:      kind,
		Payload:   raw,
		CreatedAt: now,
	}, nil
}

func (s *Store) ListEventsSince(ctx context.Context, missionID string, sinceID int64, limit int) ([]Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, mission_id, task_id, run_id, kind, payload_json, created_at
		 FROM events WHERE (? = '' OR mission_id = ?) AND id > ? ORDER BY id ASC LIMIT ?`,
		missionID, missionID, sinceID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var out []Event
	for rows.Next() {
		var e Event
		var raw, created string
		if err := rows.Scan(&e.ID, &e.MissionID, &e.TaskID, &e.RunID, &e.Kind, &raw, &created); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		e.Payload = json.RawMessage(raw)
		e.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) CreateEscalation(ctx context.Context, e Escalation) error {
	opts, err := json.Marshal(e.Options)
	if err != nil {
		return fmt.Errorf("marshal options: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO escalations (id, mission_id, task_id, code, prompt, options_json, status, resolution, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, '', ?)`,
		e.ID, e.MissionID, e.TaskID, e.Code, e.Prompt, string(opts), e.Status, now,
	)
	return err
}

func (s *Store) ResolveEscalation(ctx context.Context, id, resolution string) (Escalation, error) {
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Escalation{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`UPDATE escalations SET status = 'resolved', resolution = ?, resolved_at = ? WHERE id = ?`,
		resolution, now.Format(time.RFC3339Nano), id,
	); err != nil {
		return Escalation{}, err
	}
	var e Escalation
	var optsJSON, created string
	var resolved sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT id, mission_id, task_id, code, prompt, options_json, status, resolution, created_at, resolved_at
		 FROM escalations WHERE id = ?`, id,
	).Scan(&e.ID, &e.MissionID, &e.TaskID, &e.Code, &e.Prompt, &optsJSON, &e.Status, &e.Resolution, &created, &resolved); err != nil {
		return Escalation{}, err
	}
	_ = json.Unmarshal([]byte(optsJSON), &e.Options)
	e.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if resolved.Valid {
		t, _ := time.Parse(time.RFC3339Nano, resolved.String)
		e.ResolvedAt = &t
	}
	return e, tx.Commit()
}

func (s *Store) ListEscalations(ctx context.Context, missionID string) ([]Escalation, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, mission_id, task_id, code, prompt, options_json, status, resolution, created_at, resolved_at
		 FROM escalations WHERE (? = '' OR mission_id = ?) ORDER BY created_at DESC`,
		missionID, missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list escalations: %w", err)
	}
	defer rows.Close()

	var out []Escalation
	for rows.Next() {
		var e Escalation
		var optsJSON, created string
		var resolved sql.NullString
		if err := rows.Scan(&e.ID, &e.MissionID, &e.TaskID, &e.Code, &e.Prompt, &optsJSON, &e.Status, &e.Resolution, &created, &resolved); err != nil {
			return nil, fmt.Errorf("scan escalation: %w", err)
		}
		_ = json.Unmarshal([]byte(optsJSON), &e.Options)
		e.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		if resolved.Valid {
			t, _ := time.Parse(time.RFC3339Nano, resolved.String)
			e.ResolvedAt = &t
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) CreateQuestion(ctx context.Context, q AgentQuestion) error {
	opts, _ := json.Marshal(q.Options)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_questions (id, mission_id, task_id, from_role, to_role, question, options_json, answer, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, '', ?, ?)`,
		q.ID, q.MissionID, q.TaskID, q.FromRole, q.ToRole, q.Question, string(opts), q.Status, now,
	)
	return err
}

func (s *Store) AnswerQuestion(ctx context.Context, id, answer string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx,
		`UPDATE agent_questions SET status = 'answered', answer = ?, answered_at = ? WHERE id = ?`,
		answer, now, id,
	)
	return err
}

func (s *Store) ListQuestions(ctx context.Context, missionID string) ([]AgentQuestion, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, mission_id, task_id, from_role, to_role, question, options_json, answer, status, created_at, answered_at
		 FROM agent_questions WHERE (? = '' OR mission_id = ?) ORDER BY created_at DESC`,
		missionID, missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	defer rows.Close()

	out := []AgentQuestion{}
	for rows.Next() {
		var q AgentQuestion
		var optsJSON, created string
		var answered sql.NullString
		if err := rows.Scan(&q.ID, &q.MissionID, &q.TaskID, &q.FromRole, &q.ToRole, &q.Question, &optsJSON, &q.Answer, &q.Status, &created, &answered); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		_ = json.Unmarshal([]byte(optsJSON), &q.Options)
		q.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		if answered.Valid {
			t, _ := time.Parse(time.RFC3339Nano, answered.String)
			q.AnsweredAt = &t
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *Store) UpsertNoteIndex(ctx context.Context, n NoteIndex) error {
	links, _ := json.Marshal(n.Links)
	tags, _ := json.Marshal(n.Tags)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO notes_index (path, note_id, type, mission_id, status, summary, links_json, tags_json, mtime)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(path) DO UPDATE SET
		   note_id = excluded.note_id,
		   type = excluded.type,
		   mission_id = excluded.mission_id,
		   status = excluded.status,
		   summary = excluded.summary,
		   links_json = excluded.links_json,
		   tags_json = excluded.tags_json,
		   mtime = excluded.mtime`,
		n.Path, n.NoteID, n.Type, n.MissionID, n.Status, n.Summary, string(links), string(tags), n.ModTime.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *Store) ListNotes(ctx context.Context, missionID string) ([]NoteIndex, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT path, note_id, type, mission_id, status, summary, links_json, tags_json, mtime
		 FROM notes_index WHERE (? = '' OR mission_id = ?) ORDER BY note_id ASC`,
		missionID, missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()

	var out []NoteIndex
	for rows.Next() {
		var n NoteIndex
		var linksJSON, tagsJSON, mtime string
		if err := rows.Scan(&n.Path, &n.NoteID, &n.Type, &n.MissionID, &n.Status, &n.Summary, &linksJSON, &tagsJSON, &mtime); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		_ = json.Unmarshal([]byte(linksJSON), &n.Links)
		_ = json.Unmarshal([]byte(tagsJSON), &n.Tags)
		n.ModTime, _ = time.Parse(time.RFC3339Nano, mtime)
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Store) ComputeEfficiency(ctx context.Context, missionID string) (EfficiencyStats, error) {
	var st EfficiencyStats
	var filter string
	var args []any
	if missionID != "" {
		filter = " WHERE mission_id = ?"
		args = append(args, missionID)
	}
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(resumed), 0) FROM runs`+filter, args...,
	).Scan(&st.TotalRuns, &st.ResumedRuns); err != nil {
		return st, err
	}

	evFilter := " WHERE kind = 'rule_transition'"
	var evArgs []any
	if missionID != "" {
		evFilter += " AND mission_id = ?"
		evArgs = append(evArgs, missionID)
	}
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events`+evFilter, evArgs...).Scan(&st.RuleTransitions)
	st.CLITransitions = st.TotalRuns

	if total := st.RuleTransitions + st.CLITransitions; total > 0 {
		st.ZeroTokenRatio = float64(st.RuleTransitions) / float64(total)
	}
	if st.TotalRuns > 0 {
		st.SessionReuseRate = float64(st.ResumedRuns) / float64(st.TotalRuns)
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT packet_bytes FROM runs`+filter+` ORDER BY packet_bytes ASC`, args...)
	if err == nil {
		defer rows.Close()
		var sizes []int
		for rows.Next() {
			var b int
			if rows.Scan(&b) == nil {
				sizes = append(sizes, b)
			}
		}
		if len(sizes) > 0 {
			st.MedianPacketByte = sizes[len(sizes)/2]
		}
	}
	return st, nil
}
