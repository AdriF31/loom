package pack

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Pack struct {
	ID              string            `yaml:"id" json:"id"`
	Title           string            `yaml:"title" json:"title"`
	Description     string            `yaml:"description" json:"description"`
	AutonomyDefault string            `yaml:"autonomy_default" json:"autonomy_default"`
	Roles           map[string]Role   `yaml:"roles" json:"roles"`
	Nodes           []Node            `yaml:"nodes" json:"nodes"`
	Dir             string            `yaml:"-" json:"-"`
	RolePrompts     map[string]string `yaml:"-" json:"-"`
}

type Role struct {
	Summary     string   `yaml:"summary" json:"summary"`
	Skills      []string `yaml:"skills" json:"skills"`
	WriteScopes []string `yaml:"write_scopes,omitempty" json:"write_scopes,omitempty"`
}

type Node struct {
	ID         string   `yaml:"id" json:"id"`
	Role       string   `yaml:"role" json:"role"`
	Kind       string   `yaml:"kind,omitempty" json:"kind,omitempty"` // agent | gate | checkpoint
	Tier       string   `yaml:"tier,omitempty" json:"tier,omitempty"` // fast | standard | deep
	DependsOn  []string `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	Reads      []string `yaml:"reads,omitempty" json:"reads,omitempty"`
	Writes     []string `yaml:"writes,omitempty" json:"writes,omitempty"`
	PreGates   []string `yaml:"pre_gates,omitempty" json:"pre_gates,omitempty"`
	PostGates  []string `yaml:"post_gates,omitempty" json:"post_gates,omitempty"`
	Prompt     string   `yaml:"prompt,omitempty" json:"prompt,omitempty"`
	Worktree   bool     `yaml:"worktree,omitempty" json:"worktree,omitempty"`
}

type Skill struct {
	ID              string   `yaml:"id" json:"id"`
	Title           string   `yaml:"title" json:"title"`
	Packs           []string `yaml:"packs" json:"packs"`
	Roles           []string `yaml:"roles" json:"roles"`
	Stages          []string `yaml:"stages" json:"stages"`
	RouterTokens    int      `yaml:"router_tokens" json:"router_tokens"`
	TargetEstTokens int      `yaml:"target_est_tokens" json:"target_est_tokens"`
	When            string   `yaml:"when" json:"when"`
	Source          string   `yaml:"source" json:"source"`
	Inline          bool     `yaml:"inline" json:"inline"`
	Body            string   `yaml:"-" json:"-"`
	Path            string   `yaml:"-" json:"path"`
}

type Registry struct {
	Packs  map[string]*Pack
	Skills map[string]*Skill
}

// Load reads skills/ and packs/ and validates every pack graph and skill reference.
func Load(packsDir, skillsDir string) (*Registry, error) {
	skills, err := loadSkills(skillsDir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(packsDir)
	if err != nil {
		return nil, fmt.Errorf("read packs dir %s: %w", packsDir, err)
	}
	packs := make(map[string]*Pack)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pdir := filepath.Join(packsDir, entry.Name())
		manifest := filepath.Join(pdir, "pack.yaml")
		raw, err := os.ReadFile(manifest)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", manifest, err)
		}
		var p Pack
		if err := yaml.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("parse %s: %w", manifest, err)
		}
		p.Dir = pdir
		if p.ID == "" {
			p.ID = entry.Name()
		}
		if p.AutonomyDefault == "" {
			p.AutonomyDefault = "checkpoint-design"
		}
		if err := validatePack(&p, skills); err != nil {
			return nil, fmt.Errorf("invalid pack %q: %w", p.ID, err)
		}
		p.RolePrompts = loadRolePrompts(filepath.Join(pdir, "roles"))
		packs[p.ID] = &p
	}
	return &Registry{Packs: packs, Skills: skills}, nil
}

func (r *Registry) SkillsFor(packID, role, stage string) []*Skill {
	return r.SkillsForAttempt(packID, role, stage, 0)
}

// SkillsForAttempt filters role-scoped skills by stage and injects `when: bugfix` skills only on retries.
func (r *Registry) SkillsForAttempt(packID, role, stage string, attemptCount int) []*Skill {
	p, ok := r.Packs[packID]
	if !ok {
		return nil
	}
	roleCfg, ok := p.Roles[role]
	if !ok {
		return nil
	}
	var out []*Skill
	for _, sid := range roleCfg.Skills {
		sk, exists := r.Skills[sid]
		if !exists {
			continue
		}
		if !matchesStage(sk.Stages, stage) {
			continue
		}
		if sk.When == "bugfix" && attemptCount == 0 {
			continue
		}
		out = append(out, sk)
	}
	return out
}

func matchesStage(allowed []string, stage string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, s := range allowed {
		if s == "all" || s == stage {
			return true
		}
	}
	return false
}

// ResolveSkillPath maps a router skill's source to the best path accessible by the active CLI agent
// (e.g. .kiro/skills for kiro, .claude/skills for claude, .agents/skills for agy/codex).
func ResolveSkillPath(root, runnerKind string, sk *Skill) string {
	if sk == nil {
		return ""
	}
	if sk.Source == "" || sk.Source == "local" {
		return sk.Path
	}
	name := filepath.Base(strings.TrimPrefix(sk.Source, "~/"))
	if idx := strings.LastIndex(sk.Source, "/"); idx >= 0 {
		name = sk.Source[idx+1:]
	}
	var candidates []string
	switch runnerKind {
	case "kiro":
		candidates = append(candidates, filepath.Join(root, ".kiro", "skills", name, "SKILL.md"))
	case "claude":
		candidates = append(candidates, filepath.Join(root, ".claude", "skills", name, "SKILL.md"))
	default:
		candidates = append(candidates, filepath.Join(root, ".agents", "skills", name, "SKILL.md"))
	}
	candidates = append(candidates,
		filepath.Join(root, ".kiro", "skills", name, "SKILL.md"),
		filepath.Join(root, ".claude", "skills", name, "SKILL.md"),
		filepath.Join(root, ".agents", "skills", name, "SKILL.md"),
	)
	if envHome := os.Getenv("LOOM_SKILLS_HOME"); envHome != "" {
		candidates = append(candidates, filepath.Join(envHome, name, "SKILL.md"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".gemini", "config", "skills", name, "SKILL.md"))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return sk.Path
}

func validatePack(p *Pack, skills map[string]*Skill) error {
	if len(p.Nodes) == 0 {
		return fmt.Errorf("must declare at least one node")
	}
	for rname, rcfg := range p.Roles {
		for _, sid := range rcfg.Skills {
			if _, ok := skills[sid]; !ok {
				return fmt.Errorf("role %q references missing skill %q", rname, sid)
			}
		}
	}
	seen := make(map[string]bool, len(p.Nodes))
	for i := range p.Nodes {
		n := &p.Nodes[i]
		if n.ID == "" {
			return fmt.Errorf("node #%d missing id", i)
		}
		if seen[n.ID] {
			return fmt.Errorf("duplicate node id %q", n.ID)
		}
		seen[n.ID] = true
		if n.Kind == "" {
			n.Kind = "agent"
		}
		if n.Tier == "" {
			n.Tier = "standard"
		}
		if n.Kind == "agent" {
			if _, ok := p.Roles[n.Role]; !ok {
				return fmt.Errorf("node %q references unknown role %q", n.ID, n.Role)
			}
		}
	}
	for _, n := range p.Nodes {
		for _, dep := range n.DependsOn {
			if !seen[dep] {
				return fmt.Errorf("node %q depends on unknown node %q", n.ID, dep)
			}
		}
	}
	return nil
}

func loadRolePrompts(dir string) map[string]string {
	out := make(map[string]string)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err == nil {
			role := strings.TrimSuffix(e.Name(), ".md")
			out[role] = strings.TrimSpace(string(b))
		}
	}
	return out
}

func loadSkills(skillsDir string) (map[string]*Skill, error) {
	out := make(map[string]*Skill)
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return nil, fmt.Errorf("read skills dir %s: %w", skillsDir, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(skillsDir, entry.Name(), "SKILL.md")
		raw, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read skill %s: %w", path, err)
		}
		fm, body := splitFrontmatter(raw)
		var sk Skill
		if len(fm) > 0 {
			if err := yaml.Unmarshal(fm, &sk); err != nil {
				return nil, fmt.Errorf("parse skill frontmatter %s: %w", path, err)
			}
		}
		if sk.ID == "" {
			sk.ID = entry.Name()
		}
		sk.Body = strings.TrimSpace(string(body))
		sk.Path = path
		out[sk.ID] = &sk
	}
	return out, nil
}

func splitFrontmatter(raw []byte) ([]byte, []byte) {
	trimmed := bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !bytes.HasPrefix(trimmed, []byte("---\n")) && !bytes.HasPrefix(trimmed, []byte("---\r\n")) {
		return nil, trimmed
	}
	rest := trimmed[4:]
	if bytes.HasPrefix(trimmed, []byte("---\r\n")) {
		rest = trimmed[5:]
	}
	idx := bytes.Index(rest, []byte("\n---\n"))
	endLen := 5
	if idx < 0 {
		idx = bytes.Index(rest, []byte("\n---\r\n"))
		endLen = 6
	}
	if idx < 0 {
		return nil, trimmed
	}
	return rest[:idx], rest[idx+endLen:]
}
