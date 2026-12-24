package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
	"loom/internal/vault"
)

type AskDirective struct {
	To       string   `json:"to"`
	Question string   `json:"question"`
	Options  []string `json:"options,omitempty"`
}

// ParseAskDirective detects a single structured LOOM_ASK JSON line emitted by an agent.
func ParseAskDirective(output string) (AskDirective, bool) {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "LOOM_ASK:") {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(trimmed, "LOOM_ASK:"))
		var d AskDirective
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			continue
		}
		d.To = strings.TrimSpace(d.To)
		d.Question = strings.TrimSpace(d.Question)
		if d.To != "" && d.Question != "" {
			return d, true
		}
	}
	return AskDirective{}, false
}

// HandleStructuredAsk routes one agent's question to another role (max 1 hop per task, 0-token router),
// records the answer in SQLite + vault/50-decisions/, and returns whether the asking task can retry.
func (c *Core) HandleStructuredAsk(ctx context.Context, m store.Mission, p *pack.Pack, t store.Task, ask AskDirective) (bool, error) {
	existing, _ := c.Store.ListQuestions(ctx, m.ID)
	for _, q := range existing {
		if q.TaskID == t.ID {
			// Max 1 hop reached — escalate to human instead of looping.
			escID := c.nextID("ESC")
			prompt := fmt.Sprintf("%s asked %s again (max 1 hop reached): %s", t.Role, ask.To, ask.Question)
			_ = c.Store.CreateEscalation(ctx, store.Escalation{
				ID:        escID,
				MissionID: m.ID,
				TaskID:    t.ID,
				Code:      "MAX_HOPS",
				Prompt:    prompt,
				Options:   ask.Options,
				Status:    "open",
			})
			_ = c.Store.UpdateTaskStatus(ctx, t.ID, "waiting_human", prompt, false)
			c.emit(ctx, m.ID, t.ID, "", "escalation_opened", map[string]any{"id": escID, "code": "MAX_HOPS", "prompt": prompt})
			return false, nil
		}
	}

	if _, ok := p.Roles[ask.To]; !ok {
		return false, fmt.Errorf("ask target role %q not found in pack %q", ask.To, p.ID)
	}

	qID := c.nextID("ASK")
	_ = c.Store.CreateQuestion(ctx, store.AgentQuestion{
		ID:        qID,
		MissionID: m.ID,
		TaskID:    t.ID,
		FromRole:  t.Role,
		ToRole:    ask.To,
		Question:  ask.Question,
		Options:   ask.Options,
		Status:    "open",
	})
	c.emit(ctx, m.ID, t.ID, "", "agent_asked", map[string]any{
		"id":       qID,
		"from":     t.Role,
		"to":       ask.To,
		"node":     t.NodeID,
		"question": ask.Question,
		"detail":   fmt.Sprintf("%s → %s: %s", t.Role, ask.To, ask.Question),
	})

	miniPacket := fmt.Sprintf("You are %s answering a single blocking question from %s (mission %s).\nQuestion: %s\nOptions: %s\nAnswer concisely in 2-4 lines with one clear decision and reason. Do not emit LOOM_ASK.",
		ask.To, t.Role, m.ID, ask.Question, strings.Join(ask.Options, " | "))

	resp := c.GetRunner().Run(ctx, runner.RunRequest{
		MissionID: m.ID,
		TaskID:    t.ID + ":ask",
		Role:      ask.To,
		ModelTier: "fast",
		WorkDir:   m.WorkspacePath,
		Packet:    miniPacket,
	})
	answer := strings.TrimSpace(resp.Output)
	if !resp.OK || answer == "" {
		answer = fmt.Sprintf("Fallback: use safest default for %q.", ask.Question)
	}
	_ = c.Store.AnswerQuestion(ctx, qID, answer)

	// Persist as an atomic Obsidian decision note so other agents never ask the same thing again.
	decID := "DEC-" + qID
	decDir := filepath.Join(m.VaultPath, "50-decisions")
	_ = os.MkdirAll(decDir, 0o755)
	summary := truncate(fmt.Sprintf("%s answered %s: %s", ask.To, t.Role, ask.Question), 155)
	decMD := fmt.Sprintf(`---
id: %s
type: decision
mission: %s
status: approved
summary: %q
links: ["[[%s]]"]
tags: [decision, agent-qa]
---

# Decision (%s → %s)

## Context
Question from **%s** during node `+"`%s`"+`: %s

## Options Considered
%s

## Chosen Option & Trade-offs
%s
`, decID, m.ID, summary, m.ID, t.Role, ask.To, t.Role, t.NodeID, ask.Question, strings.Join(ask.Options, ", "), answer)
	_ = os.WriteFile(filepath.Join(decDir, decID+".md"), []byte(decMD), 0o644)
	_, _ = vault.IndexVault(ctx, c.Store, m.VaultPath)

	c.emit(ctx, m.ID, t.ID, "", "agent_answered", map[string]any{
		"id":     qID,
		"from":   ask.To,
		"to":     t.Role,
		"node":   t.NodeID,
		"answer": truncate(answer, 220),
		"detail": fmt.Sprintf("%s → %s: %s", ask.To, t.Role, truncate(answer, 140)),
	})

	// Re-queue asking task with the resolved answer as context.
	_ = c.Store.UpdateTaskStatus(ctx, t.ID, "pending", fmt.Sprintf("Resolved Q&A (%s → %s): %s", t.Role, ask.To, truncate(answer, 240)), false)
	return true, nil
}
