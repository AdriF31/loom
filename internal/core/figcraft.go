package core

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
)

func usesFigCraft(packID string) bool {
	return packID == "ui-ux-design" || packID == "software-engineering"
}

// FindFigCraftCLI locates the figcraft-cli binary from env, PATH, or common install paths.
func FindFigCraftCLI() string {
	if env := os.Getenv("FIGCRAFT_CLI"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	if p, err := exec.LookPath("figcraft-cli"); err == nil {
		return p
	}
	var candidates []string
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, "Documents", "storytold-figcraft", "target", "release", "figcraft-cli"),
			filepath.Join(home, ".local", "bin", "figcraft-cli"),
			filepath.Join(home, "figcraft", "target", "release", "figcraft-cli"),
		)
	}
	candidates = append(candidates, "/opt/figcraft/figcraft-cli", "/usr/local/bin/figcraft-cli")
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// EnsureProjectFigCraftMCP writes headless figcraft-cli MCP configs scoped strictly to <project>/vault/30-design
// for Kiro (.kiro/settings/mcp.json), Claude Code (.mcp.json), and agy (.gemini/mcp_config.json).
func EnsureProjectFigCraftMCP(projectDir, vaultPath string) bool {
	bin := FindFigCraftCLI()
	if bin == "" {
		return false
	}
	designRoot := filepath.Join(vaultPath, "30-design")
	if err := os.MkdirAll(designRoot, 0o755); err != nil {
		return false
	}
	entry := map[string]any{
		"command": bin,
		"args": []string{
			"mcp",
			"--headless",
			"--automation-read-root", designRoot,
			"--automation-write-root", designRoot,
		},
	}
	targets := []string{
		filepath.Join(projectDir, ".kiro", "settings", "mcp.json"),
		filepath.Join(projectDir, ".mcp.json"),
		filepath.Join(projectDir, ".gemini", "mcp_config.json"),
	}
	wroteAny := false
	for _, cfgPath := range targets {
		if upsertMCPServer(cfgPath, "figcraft", entry) == nil {
			wroteAny = true
		}
	}
	return wroteAny
}

func upsertMCPServer(cfgPath, name string, entry map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		return err
	}
	root := map[string]any{}
	if raw, err := os.ReadFile(cfgPath); err == nil && len(raw) > 0 {
		_ = json.Unmarshal(raw, &root)
	}
	servers, ok := root["mcpServers"].(map[string]any)
	if !ok {
		servers = map[string]any{}
	}
	servers[name] = entry
	root["mcpServers"] = servers
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, append(out, '\n'), 0o644)
}
