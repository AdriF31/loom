package core

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"loom/internal/dag"
	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
	"loom/internal/vault"
	"loom/internal/worktree"
)

const MaxSessionTurns = 6

type CreateMissionInput struct {
	ProjectID     string `json:"project_id"`
	Title         string `json:"title"`
	PackID        string `json:"pack_id"`
	Goal          string `json:"goal"`
	Autonomy      string `json:"autonomy"`
	WorkspacePath string `json:"workspace_path"`
	VaultPath     string `json:"vault_path"`
}

type Core struct {
	Store    *store.Store
	Registry *pack.Registry
	Runner   runner.Runner
	Logger   *slog.Logger

	defaultWorkspace string
	defaultVault     string
	projectsDir      string

	runnerMu sync.RWMutex

	stateMu sync.RWMutex
	paused  bool

	inFlight sync.Map // missionID -> struct{} prevents overlapping ticks in StartLoop

	subMu sync.RWMutex
	subs  map[chan store.Event]struct{}
	seqMu sync.Mutex
	seq   int
}

func (c *Core) GetRunner() runner.Runner {
	c.runnerMu.RLock()
	defer c.runnerMu.RUnlock()
	return c.Runner
}

// SwitchRunner swaps the active CLI runner seamlessly while in-flight runs finish safely.
func (c *Core) SwitchRunner(ctx context.Context, kind, binOverride string) (string, error) {
	next, err := runner.NewByKind(kind, binOverride)
	if err != nil {
		return "", err
	}
	c.runnerMu.Lock()
	prev := c.Runner.Kind()
	c.Runner = next
	c.runnerMu.Unlock()
	c.emit(ctx, "", "", "", "runner_switched", map[string]any{"from": prev, "to": next.Kind()})
	return next.Kind(), nil
}

func (c *Core) SetPaused(p bool) {
	c.stateMu.Lock()
	c.paused = p
	c.stateMu.Unlock()
}

func (c *Core) IsPaused() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.paused
}

// StartLoop runs the autonomous background scheduler and periodic Obsidian vault re-index.
func (c *Core) StartLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 3 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if c.IsPaused() {
				continue
			}
			if c.defaultVault != "" {
				_, _ = vault.IndexVault(ctx, c.Store, c.defaultVault)
			}
			if projs, err := c.Store.ListProjects(ctx); err == nil {
				for _, p := range projs {
					if p.VaultPath != "" && p.VaultPath != c.defaultVault {
						_, _ = vault.IndexVault(ctx, c.Store, p.VaultPath)
					}
				}
			}
			missions, err := c.Store.ListMissions(ctx)
			if err != nil {
				continue
			}
			// 0-token PM Queue Dispatcher: build BL-### dependency maps per project and status map.
			blStatus := make(map[string]map[string]string) // projectID -> BL-### -> mission status
			blDeps := make(map[string]map[string][]string) // projectID -> BL-### -> []BL-###
			for _, m := range missions {
				if m.ProjectID == "" {
					continue
				}
				if ids := blIDRe.FindString(m.Title); ids != "" {
					if blStatus[m.ProjectID] == nil {
						blStatus[m.ProjectID] = make(map[string]string)
					}
					blStatus[m.ProjectID][ids] = m.Status
				}
				if _, loaded := blDeps[m.ProjectID]; !loaded {
					blDeps[m.ProjectID] = make(map[string][]string)
					if items, exists, berr := c.GetProjectBacklog(ctx, m.ProjectID); berr == nil && exists {
						for _, it := range items {
							blDeps[m.ProjectID][it.ID] = it.DependsOn
						}
					}
				}
			}
			// ListMissions returns newest-first for the UI; dispatch FIFO (oldest / BL-001 first).
			for i := len(missions) - 1; i >= 0; i-- {
				m := missions[i]
				if m.Status != "active" {
					continue
				}
				if m.ProjectID != "" {
					if blID := blIDRe.FindString(m.Title); blID != "" {
						blocked := false
						for _, dep := range blDeps[m.ProjectID][blID] {
							if st, ok := blStatus[m.ProjectID][dep]; ok && st != "done" {
								blocked = true
								break
							}
						}
						if blocked {
							continue
						}
					}
				}
				mID := m.ID
				if _, busy := c.inFlight.LoadOrStore(mID, struct{}{}); busy {
					continue
				}
				go func() {
					defer c.inFlight.Delete(mID)
					if err := c.TickMission(ctx, mID); err != nil {
						c.Logger.Warn("background tick failed", "mission", mID, "err", err)
					}
				}()
			}
		}
	}
}

func New(st *store.Store, reg *pack.Registry, r runner.Runner, workspace, vaultDir string, logger *slog.Logger) *Core {
	if logger == nil {
		logger = slog.Default()
	}
	return &Core{
		Store:            st,
		Registry:         reg,
		Runner:           r,
		Logger:           logger,
		defaultWorkspace: workspace,
		defaultVault:     vaultDir,
		subs:             make(map[chan store.Event]struct{}),
	}
}

func (c *Core) Subscribe() (<-chan store.Event, func()) {
	ch := make(chan store.Event, 64)
	c.subMu.Lock()
	c.subs[ch] = struct{}{}
	c.subMu.Unlock()
	unsub := func() {
		c.subMu.Lock()
		if _, ok := c.subs[ch]; ok {
			delete(c.subs, ch)
			close(ch)
		}
		c.subMu.Unlock()
	}
	return ch, unsub
}

func (c *Core) emit(ctx context.Context, missionID, taskID, runID, kind string, payload any) {
	ev, err := c.Store.AppendEvent(ctx, missionID, taskID, runID, kind, payload)
	if err != nil {
		c.Logger.Error("append event failed", "kind", kind, "err", err)
		return
	}
	c.subMu.RLock()
	for ch := range c.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	c.subMu.RUnlock()
}

func (c *Core) nextID(prefix string) string {
	c.seqMu.Lock()
	defer c.seqMu.Unlock()
	c.seq++
	return fmt.Sprintf("%s-%d-%03d", prefix, time.Now().Unix()%10000, c.seq)
}

func (c *Core) SetProjectsDir(dir string) {
	c.projectsDir = dir
}

func (c *Core) CreateMission(ctx context.Context, in CreateMissionInput) (store.Mission, error) {
	if in.ProjectID != "" {
		proj, err := c.Store.GetProject(ctx, in.ProjectID)
		if err != nil {
			return store.Mission{}, fmt.Errorf("unknown project %q", in.ProjectID)
		}
		// One project = one preset/pack. Follow-up missions always inherit it.
		in.PackID = proj.PackID
		if in.Autonomy == "" && proj.Autonomy != "" {
			in.Autonomy = proj.Autonomy
		}
		if in.WorkspacePath == "" {
			in.WorkspacePath = proj.DirPath
		}
		if in.VaultPath == "" {
			in.VaultPath = proj.VaultPath
		}
		if usesFigCraft(proj.PackID) {
			_ = EnsureProjectFigCraftMCP(in.WorkspacePath, in.VaultPath)
		}
	}
	p, ok := c.Registry.Packs[in.PackID]
	if !ok {
		return store.Mission{}, fmt.Errorf("unknown pack %q", in.PackID)
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Goal) == "" {
		return store.Mission{}, fmt.Errorf("title and goal are required")
	}
	ws := in.WorkspacePath
	if ws == "" {
		ws = c.defaultWorkspace
	}
	vd := in.VaultPath
	if vd == "" {
		vd = c.defaultVault
	}
	autonomy := in.Autonomy
	if autonomy == "" {
		autonomy = p.AutonomyDefault
	}
	mID := c.nextID("MSN")
	m := store.Mission{
		ID:            mID,
		ProjectID:     in.ProjectID,
		Title:         strings.TrimSpace(in.Title),
		PackID:        p.ID,
		Goal:          strings.TrimSpace(in.Goal),
		Autonomy:      autonomy,
		Status:        "active",
		WorkspacePath: ws,
		VaultPath:     vd,
	}
	tasks := make([]store.Task, 0, len(p.Nodes))
	var edges []store.Edge
	for _, n := range p.Nodes {
		tasks = append(tasks, store.Task{
			ID:     fmt.Sprintf("%s:%s", mID, n.ID),
			NodeID: n.ID,
			Role:   n.Role,
			Kind:   n.Kind,
			Tier:   n.Tier,
			Status: "pending",
		})
		for _, dep := range n.DependsOn {
			edges = append(edges, store.Edge{
				MissionID: mID,
				FromNode:  dep,
				ToNode:    n.ID,
			})
		}
	}
	if err := c.Store.CreateMissionWithGraph(ctx, m, tasks, edges); err != nil {
		return store.Mission{}, err
	}
	c.emit(ctx, m.ID, "", "", "mission_created", map[string]any{"pack_id": p.ID, "title": m.Title})
	return c.Store.GetMission(ctx, m.ID)
}

// TickMission advances all ready nodes for a mission once (0-token gates, checkpoints, or CLI runs).
func (c *Core) TickMission(ctx context.Context, missionID string) error {
	m, err := c.Store.GetMission(ctx, missionID)
	if err != nil {
		return err
	}
	if m.Status != "active" {
		return nil
	}
	p, ok := c.Registry.Packs[m.PackID]
	if !ok {
		return fmt.Errorf("missing pack %q for mission %s", m.PackID, m.ID)
	}
	nodeByID := make(map[string]pack.Node, len(p.Nodes))
	for _, n := range p.Nodes {
		nodeByID[n.ID] = n
	}

	tasks, err := c.Store.ListTasks(ctx, m.ID)
	if err != nil {
		return err
	}
	edges, err := c.Store.ListEdges(ctx, m.ID)
	if err != nil {
		return err
	}

	ready := dag.ReadyNodes(tasks, edges)
	if len(ready) == 1 {
		t := ready[0]
		if err := c.executeNode(ctx, m, p, t, nodeByID[t.NodeID]); err != nil {
			c.Logger.Error("execute node failed", "mission", m.ID, "node", t.NodeID, "err", err)
		}
	} else if len(ready) > 1 {
		var wg sync.WaitGroup
		for _, t := range ready {
			wg.Add(1)
			go func(task store.Task) {
				defer wg.Done()
				if err := c.executeNode(ctx, m, p, task, nodeByID[task.NodeID]); err != nil {
					c.Logger.Error("execute node failed", "mission", m.ID, "node", task.NodeID, "err", err)
				}
			}(t)
		}
		wg.Wait()
	}

	// Mark mission done when all tasks reached done/skipped.
	tasks, err = c.Store.ListTasks(ctx, m.ID)
	if err != nil {
		return err
	}
	allDone := len(tasks) > 0
	for _, t := range tasks {
		if t.Status != "done" && t.Status != "skipped" {
			allDone = false
			break
		}
	}
	if allDone {
		_ = c.Store.UpdateMissionStatus(ctx, m.ID, "done")
		c.emit(ctx, m.ID, "", "", "mission_done", map[string]any{"mission_id": m.ID})
	}
	return nil
}

func (c *Core) executeNode(ctx context.Context, m store.Mission, p *pack.Pack, t store.Task, node pack.Node) error {
	ec := dag.EvalContext{
		WorkspacePath: m.WorkspacePath,
		VaultPath:     m.VaultPath,
		MissionID:     m.ID,
		Writes:        node.Writes,
		Store:         c.Store,
	}

	switch node.Kind {
	case "checkpoint":
		// Feature missions (BL-002+) reuse the locked DESIGN_SYSTEM.md (0 tokens) instead of re-picking.
		if m.PackID == "ui-ux-design" && node.ID == "human_pick" && HasDesignSystem(m.VaultPath) {
			_ = c.Store.UpdateTaskStatus(ctx, t.ID, "skipped", "", false)
			c.emit(ctx, m.ID, t.ID, "", "rule_transition", map[string]any{"node": node.ID, "outcome": "skipped_design_system_locked"})
			return nil
		}
		// In Full Auto mode, deterministically auto-pick the first exported direction (0 tokens)
		// and record it as a resolved escalation so downstream packets carry the committed dials.
		if m.Autonomy == "full" && node.ID == "human_pick" {
			pick := c.autoPickDirectionSmart(ctx, m)
			if pick != "" {
				escID := c.nextID("ESC")
				if err := c.Store.CreateEscalation(ctx, store.Escalation{
					ID:        escID,
					MissionID: m.ID,
					TaskID:    t.ID,
					Code:      "CHECKPOINT",
					Prompt:    node.Prompt,
					Status:    "open",
				}); err == nil {
					_, _ = c.Store.ResolveEscalation(ctx, escID, pick)
				}
				_ = c.Store.UpdateTaskStatus(ctx, t.ID, "done", "", false)
				c.emit(ctx, m.ID, t.ID, "", "rule_transition", map[string]any{"node": node.ID, "outcome": "auto_picked_full_auto", "pick": pick})
				return nil
			}
			_ = c.Store.UpdateTaskStatus(ctx, t.ID, "skipped", "", false)
			c.emit(ctx, m.ID, t.ID, "", "rule_transition", map[string]any{"node": node.ID, "outcome": "skipped_full_auto"})
			return nil
		}
		escID := c.nextID("ESC")
		prompt := node.Prompt
		if prompt == "" {
			prompt = fmt.Sprintf("Human review required for %s.", node.ID)
		}
		if err := c.Store.CreateEscalation(ctx, store.Escalation{
			ID:        escID,
			MissionID: m.ID,
			TaskID:    t.ID,
			Code:      "CHECKPOINT",
			Prompt:    prompt,
			Status:    "open",
		}); err != nil {
			return err
		}
		_ = c.Store.UpdateTaskStatus(ctx, t.ID, "waiting_human", "", false)
		c.emit(ctx, m.ID, t.ID, "", "escalation_opened", map[string]any{"id": escID, "prompt": prompt})
		return nil

	case "gate":
		results, ok := dag.RunGates(ctx, node.PostGates, ec)
		if ok {
			_ = c.Store.UpdateTaskStatus(ctx, t.ID, "done", "", false)
			c.emit(ctx, m.ID, t.ID, "", "rule_transition", map[string]any{"node": node.ID, "gates": results, "outcome": "done"})
			return nil
		}
		reason := firstFailure(results)
		_ = c.Store.UpdateTaskStatus(ctx, t.ID, "failed", reason, true)
		c.emit(ctx, m.ID, t.ID, "", "gate_failed", map[string]any{"node": node.ID, "gates": results})
		return nil
	}

	// Feature missions (BL-002+) inherit the locked DESIGN_SYSTEM.md from BL-001 and skip
	// re-exploring 3 visual worlds (saves ~40-50% tokens and prevents visual drift).
	if m.PackID == "ui-ux-design" && node.ID == "variants" && HasDesignSystem(m.VaultPath) {
		_ = c.Store.UpdateTaskStatus(ctx, t.ID, "skipped", "", false)
		c.emit(ctx, m.ID, t.ID, "", "rule_transition", map[string]any{"node": node.ID, "outcome": "skipped_design_system_locked"})
		return nil
	}

	// Agent node: pre-gates (0 tokens).
	if len(node.PreGates) > 0 {
		results, ok := dag.RunGates(ctx, node.PreGates, ec)
		if !ok {
			reason := firstFailure(results)
			_ = c.Store.UpdateTaskStatus(ctx, t.ID, "failed", reason, true)
			c.emit(ctx, m.ID, t.ID, "", "gate_failed", map[string]any{"node": node.ID, "phase": "pre", "gates": results})
			return nil
		}
		c.emit(ctx, m.ID, t.ID, "", "rule_transition", map[string]any{"node": node.ID, "phase": "pre", "outcome": "pass"})
	}

	var userPick string
	if escs, err := c.Store.ListEscalations(ctx, m.ID); err == nil {
		for _, e := range escs {
			if e.Status == "resolved" && e.Resolution != "" {
				userPick = e.Resolution
				break
			}
		}
	}
	// Opportunistically capture 360/768/1280 screenshots (0 tokens) before critique
	// so the critic inspects rendered pixels when a headless browser is installed.
	if node.ID == "critique" {
		if n := CapturePrototypeScreenshots(ctx, m.VaultPath, m.ID); n > 0 {
			c.emit(ctx, m.ID, t.ID, "", "screenshots_captured", map[string]any{"count": n})
		}
	}
	activeRunner := c.GetRunner()
	skills := c.Registry.SkillsForAttempt(p.ID, node.Role, node.ID, t.AttemptCount)
	packet, err := vault.BuildContextPacket(ctx, c.Store, vault.PacketRequest{
		MissionID:   m.ID,
		MissionGoal: m.Goal,
		RootDir:     m.WorkspacePath,
		VaultPath:   m.VaultPath,
		RunnerKind:  activeRunner.Kind(),
		Node:        node,
		RolePrompt:  p.RolePrompts[node.Role],
		Skills:      skills,
		LastError:   t.LastError,
		UserPick:    userPick,
	})
	if err != nil {
		return err
	}

	workDir := m.WorkspacePath
	if node.Worktree {
		if wtPath, wtErr := worktree.Acquire(ctx, m.WorkspacePath, fmt.Sprintf("%s-%s", m.ID, node.ID)); wtErr == nil {
			workDir = wtPath
		} else {
			c.Logger.Debug("worktree unavailable, falling back to workspace", "node", node.ID, "err", wtErr)
		}
	}

	// Reuse persistent session if under MaxSessionTurns (keyed per mission, role, runnerKind).
	sess, found, _ := c.Store.GetActiveSession(ctx, m.ID, node.Role, activeRunner.Kind())
	resumeID := ""
	if found && sess.TurnCount < MaxSessionTurns {
		resumeID = sess.CLISessionID
	} else if found {
		sess.Status = "rotated"
		_ = c.Store.SaveSession(ctx, sess)
		found = false
	}

	runID := c.nextID("RUN")
	_ = c.Store.UpdateTaskStatus(ctx, t.ID, "running", "", true)
	c.emit(ctx, m.ID, t.ID, runID, "run_started", map[string]any{
		"node":         node.ID,
		"role":         node.Role,
		"runner":       activeRunner.Kind(),
		"model_tier":   node.Tier,
		"resumed":      resumeID != "",
		"packet_bytes": packet.Bytes,
		"skills":       packet.SkillsUsed,
	})

	resp := activeRunner.Run(ctx, runner.RunRequest{
		MissionID:    m.ID,
		TaskID:       t.ID,
		Role:         node.Role,
		ModelTier:    node.Tier,
		WorkDir:      workDir,
		Packet:       packet.Markdown,
		CLISessionID: resumeID,
		OnEvent: func(ev runner.RunEvent) {
			c.emit(ctx, m.ID, t.ID, runID, ev.Kind, map[string]any{
				"role":   node.Role,
				"node":   node.ID,
				"runner": activeRunner.Kind(),
				"tool":   ev.Tool,
				"detail": ev.Detail,
				"ts":     ev.TS.Format(time.RFC3339),
			})
		},
	})

	if resp.CLISessionID != "" {
		if !found {
			sess = store.Session{
				ID:           c.nextID("SES"),
				MissionID:    m.ID,
				Role:         node.Role,
				RunnerKind:   activeRunner.Kind(),
				CLISessionID: resp.CLISessionID,
				TurnCount:    0,
				Status:       "active",
			}
		}
		sess.TurnCount++
		sess.Status = "active"
		_ = c.Store.SaveSession(ctx, sess)
	}

	status := "ok"
	if !resp.OK {
		status = "failed"
	}
	_ = c.Store.InsertRun(ctx, store.Run{
		ID:           runID,
		MissionID:    m.ID,
		TaskID:       t.ID,
		SessionID:    sess.ID,
		RunnerKind:   activeRunner.Kind(),
		ModelTier:    node.Tier,
		Resumed:      resp.Resumed,
		PacketBytes:  packet.Bytes,
		EstTokensIn:  packet.EstTokens,
		EstTokensOut: resp.EstTokensOut,
		DurationMS:   resp.Duration.Milliseconds(),
		ExitCode:     resp.ExitCode,
		Status:       status,
		SkillsUsed:   packet.SkillsUsed,
		Summary:      truncate(resp.Output, 240),
	})

	if !resp.OK {
		_ = c.Store.UpdateTaskStatus(ctx, t.ID, "failed", resp.Err, false)
		c.emit(ctx, m.ID, t.ID, runID, "run_failed", map[string]any{"err": resp.Err, "exit_code": resp.ExitCode})
		c.escalateFailure(ctx, m.ID, t.ID, node.ID, resp.Err)
		return nil
	}

	// Structured Ask Protocol (max 1 hop, 0-token router).
	if ask, hasAsk := ParseAskDirective(resp.Output); hasAsk {
		if _, err := c.HandleStructuredAsk(ctx, m, p, t, ask); err == nil {
			return nil
		}
	}

	// Re-index vault after agent finishes so post-gates see fresh notes.
	if m.VaultPath != "" {
		_, _ = vault.IndexVault(ctx, c.Store, m.VaultPath)
	}

	if len(node.PostGates) > 0 {
		results, ok := dag.RunGates(ctx, node.PostGates, ec)
		if !ok {
			reason := firstFailure(results)
			// Auto-retry once with exact gate error context before stopping at failed.
			if t.AttemptCount == 0 {
				_ = c.Store.UpdateTaskStatus(ctx, t.ID, "pending", reason, false)
				c.emit(ctx, m.ID, t.ID, runID, "task_auto_retry", map[string]any{"node": node.ID, "reason": reason})
				return nil
			}
			_ = c.Store.UpdateTaskStatus(ctx, t.ID, "failed", reason, false)
			c.emit(ctx, m.ID, t.ID, runID, "gate_failed", map[string]any{"node": node.ID, "phase": "post", "gates": results})
			c.escalateFailure(ctx, m.ID, t.ID, node.ID, reason)
			return nil
		}
		c.emit(ctx, m.ID, t.ID, runID, "rule_transition", map[string]any{"node": node.ID, "phase": "post", "outcome": "pass"})
	}

	_ = c.Store.UpdateTaskStatus(ctx, t.ID, "done", "", false)
	c.emit(ctx, m.ID, t.ID, runID, "run_done", map[string]any{"node": node.ID, "resumed": resp.Resumed, "duration_ms": resp.Duration.Milliseconds()})
	if m.PackID == "ui-ux-design" && node.ID == "polish" {
		if ExportDesignSystemFromHTML(m.VaultPath, m.ID) {
			c.emit(ctx, m.ID, t.ID, "", "design_system_locked", map[string]any{"source_mission": m.ID, "path": "vault/30-design/DESIGN_SYSTEM.md"})
		}
	}
	return nil
}

func (c *Core) ResolveEscalation(ctx context.Context, escID, resolution string) (store.Escalation, error) {
	esc, err := c.Store.ResolveEscalation(ctx, escID, resolution)
	if err != nil {
		return store.Escalation{}, err
	}
	if strings.HasPrefix(resolution, "changes:") {
		feedback := strings.TrimSpace(strings.TrimPrefix(resolution, "changes:"))
		if feedback == "" {
			feedback = "Please review and improve the final deliverable."
		}
		tasks, _ := c.Store.ListTasks(ctx, esc.MissionID)
		targetID := ""
		// Prefer a task named "polish" if present; otherwise pick the last non-checkpoint task.
		for _, t := range tasks {
			if t.NodeID == "polish" {
				targetID = t.ID
				break
			}
		}
		if targetID == "" {
			for i := len(tasks) - 1; i >= 0; i-- {
				if tasks[i].Kind != "checkpoint" && tasks[i].ID != esc.TaskID {
					targetID = tasks[i].ID
					break
				}
			}
		}
		// Persist review note inside the mission vault and record taste feedback.
		if m, merr := c.Store.GetMission(ctx, esc.MissionID); merr == nil && m.VaultPath != "" {
			dir := filepath.Join(m.VaultPath, "50-decisions")
			_ = os.MkdirAll(dir, 0o755)
			note := fmt.Sprintf("---\nid: REVIEW-%s\ntype: decision\nmission: %s\nstatus: open\nsummary: Human requested changes at signoff.\n---\n\n# Human Review Feedback\n\n%s\n", esc.MissionID, esc.MissionID, feedback)
			_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("REVIEW-%s.md", esc.MissionID)), []byte(note), 0o644)
			recordTasteFeedback(m.VaultPath, esc.MissionID, "avoid", feedback)
		}
		if targetID != "" {
			_ = c.Store.UpdateTaskStatus(ctx, targetID, "pending", "Human review feedback — fix every item below:\n"+feedback, false)
			_ = c.Store.UpdateTaskStatus(ctx, esc.TaskID, "pending", "", false)
			_ = c.Store.UpdateMissionStatus(ctx, esc.MissionID, "active")
			c.emit(ctx, esc.MissionID, targetID, "", "changes_requested", map[string]any{"id": esc.ID, "feedback": feedback})
			return esc, nil
		}
	}
	if strings.HasSuffix(esc.TaskID, ":human_pick") && strings.TrimSpace(resolution) != "" {
		if m, merr := c.Store.GetMission(ctx, esc.MissionID); merr == nil && m.VaultPath != "" {
			recordTasteFeedback(m.VaultPath, esc.MissionID, "pick", resolution)
		}
	}
	_ = c.Store.UpdateTaskStatus(ctx, esc.TaskID, "done", "", false)
	c.emit(ctx, esc.MissionID, esc.TaskID, "", "escalation_resolved", map[string]any{"id": esc.ID, "resolution": resolution})
	return esc, nil
}

// RetryTask re-queues a failed task while preserving its attempt_count and last_error
// so the Context Packer feeds the failure reason and activates bugfix skills.
func (c *Core) RetryTask(ctx context.Context, missionID, taskID string) error {
	tasks, err := c.Store.ListTasks(ctx, missionID)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if t.ID == taskID {
			if err := c.Store.UpdateTaskStatus(ctx, t.ID, "pending", t.LastError, false); err != nil {
				return err
			}
			_ = c.Store.UpdateMissionStatus(ctx, missionID, "active")
			c.emit(ctx, missionID, t.ID, "", "task_retried", map[string]any{"node": t.NodeID, "attempt": t.AttemptCount})
			return nil
		}
	}
	return fmt.Errorf("task %q not found in mission %q", taskID, missionID)
}

// escalateFailure surfaces terminal task failures as an open escalation so
// dependent backlog missions never deadlock silently.
func (c *Core) escalateFailure(ctx context.Context, missionID, taskID, nodeID, reason string) {
	escID := c.nextID("ESC")
	prompt := fmt.Sprintf("Task %q failed and is blocking downstream steps: %s", nodeID, truncate(reason, 220))
	if err := c.Store.CreateEscalation(ctx, store.Escalation{
		ID:        escID,
		MissionID: missionID,
		TaskID:    taskID,
		Code:      "TASK_FAILED",
		Prompt:    prompt,
		Status:    "open",
	}); err == nil {
		c.emit(ctx, missionID, taskID, "", "escalation_opened", map[string]any{"id": escID, "code": "TASK_FAILED", "prompt": prompt})
	}
}

func firstFailure(results []dag.GateResult) string {
	for _, r := range results {
		if !r.Passed {
			return fmt.Sprintf("%s: %s", r.Gate, r.Reason)
		}
	}
	return "gate failed"
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
