package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"loom/internal/core"
	"loom/internal/runner"
	"loom/internal/store"
	"loom/internal/vault"
)

type Server struct {
	Core      *core.Core
	Token     string // required when listening on non-loopback
	Mux       *http.ServeMux
	VaultPath string
}

func NewServer(c *core.Core, token, vaultPath string) *Server {
	s := &Server{
		Core:      c,
		Token:     token,
		Mux:       http.NewServeMux(),
		VaultPath: vaultPath,
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.authMiddleware(s.Mux)
}

func (s *Server) routes() {
	s.Mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	s.Mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Core.Store.Ping(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error", "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	s.Mux.HandleFunc("GET /api/packs", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Core.Registry.Packs)
	})
	s.Mux.HandleFunc("GET /api/skills", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Core.Registry.Skills)
	})

	s.Mux.HandleFunc("GET /api/projects", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Core.Store.ListProjects(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if list == nil {
			list = []store.Project{}
		}
		writeJSON(w, http.StatusOK, list)
	})
	s.Mux.HandleFunc("POST /api/projects", func(w http.ResponseWriter, r *http.Request) {
		var in core.CreateProjectInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		p, err := s.Core.CreateProject(r.Context(), in)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, p)
	})
	s.Mux.HandleFunc("DELETE /api/projects/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body struct {
			Mode        string `json:"mode"` // remove | purge
			ConfirmName string `json:"confirm_name"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		mode := strings.ToLower(strings.TrimSpace(body.Mode))
		if mode != "remove" && mode != "purge" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "mode must be 'remove' or 'purge'"})
			return
		}
		proj, err := s.Core.DeleteProject(r.Context(), id, body.ConfirmName, mode == "purge")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": proj.ID, "name": proj.Name, "mode": mode})
	})
	s.Mux.HandleFunc("GET /api/projects/{id}/backlog", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		items, exists, err := s.Core.GetProjectBacklog(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"exists": exists, "items": items})
	})
	s.Mux.HandleFunc("POST /api/projects/{id}/backlog/plan", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		items, err := s.Core.PlanProjectBacklog(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	})
	s.Mux.HandleFunc("POST /api/projects/{id}/backlog/launch", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		created, err := s.Core.LaunchBacklogMissions(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"created": created})
	})
	s.Mux.HandleFunc("GET /api/projects/{id}/outputs", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		proj, err := s.Core.Store.GetProject(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "project not found"})
			return
		}
		type outputItem struct {
			Name      string `json:"name"`
			RelPath   string `json:"rel_path"`
			Category  string `json:"category"` // design | docs | code
			Ext       string `json:"ext"`
			SizeBytes int64  `json:"size_bytes"`
			ModTime   int64  `json:"mod_time"`
			URL       string `json:"url"`
		}
		skipDirs := map[string]bool{
			".git": true, "node_modules": true, ".loom": true,
			".kiro": true, ".agents": true, ".claude": true, ".gemini": true,
			"90-templates": true,
		}
		items := []outputItem{}
		_ = filepath.WalkDir(proj.DirPath, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				if skipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(proj.DirPath, p)
			if err != nil {
				return nil
			}
			relSlash := filepath.ToSlash(rel)
			if relSlash == "README.md" || relSlash == "AGENTS.md" || relSlash == "vault/10-missions/PROJECT.md" {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(d.Name()))
			cat := classifyOutput(relSlash, ext)
			items = append(items, outputItem{
				Name:      d.Name(),
				RelPath:   relSlash,
				Category:  cat,
				Ext:       strings.TrimPrefix(ext, "."),
				SizeBytes: info.Size(),
				ModTime:   info.ModTime().Unix(),
				URL:       fmt.Sprintf("/api/projects/%s/outputs/file?path=%s&v=%d", proj.ID, relSlash, info.ModTime().Unix()),
			})
			return nil
		})
		sort.Slice(items, func(i, j int) bool {
			if items[i].Category != items[j].Category {
				return items[i].Category < items[j].Category
			}
			return items[i].ModTime > items[j].ModTime
		})
		writeJSON(w, http.StatusOK, items)
	})
	s.Mux.HandleFunc("GET /api/projects/{id}/outputs/file", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		rel := r.URL.Query().Get("path")
		if rel == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}
		proj, err := s.Core.Store.GetProject(r.Context(), id)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		absBase, err := filepath.Abs(proj.DirPath)
		if err != nil {
			http.Error(w, "invalid project dir", http.StatusInternalServerError)
			return
		}
		absTarget, err := filepath.Abs(filepath.Join(absBase, filepath.Clean("/"+rel)))
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}
		checkRel, err := filepath.Rel(absBase, absTarget)
		if err != nil || checkRel == "." || strings.HasPrefix(checkRel, "..") {
			http.Error(w, "forbidden path", http.StatusForbidden)
			return
		}
		f, err := os.Open(absTarget)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		ext := strings.ToLower(filepath.Ext(absTarget))
		if r.URL.Query().Get("download") == "1" || ext == ".figcraft" {
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(absTarget)))
		}
		switch ext {
		case ".html":
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self' 'unsafe-inline' https:; script-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data: https:;")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".md", ".txt", ".go", ".ts", ".tsx", ".js", ".jsx", ".css", ".json", ".yaml", ".yml", ".sql", ".py", ".sh":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		}
		http.ServeContent(w, r, filepath.Base(absTarget), info.ModTime(), f)
	})

	s.Mux.HandleFunc("GET /api/missions", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.Core.Store.ListMissions(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if pid := r.URL.Query().Get("project_id"); pid != "" {
			filtered := []store.Mission{}
			for _, m := range list {
				if m.ProjectID == pid {
					filtered = append(filtered, m)
				}
			}
			writeJSON(w, http.StatusOK, filtered)
			return
		}
		if list == nil {
			list = []store.Mission{}
		}
		writeJSON(w, http.StatusOK, list)
	})
	s.Mux.HandleFunc("POST /api/missions", func(w http.ResponseWriter, r *http.Request) {
		var in core.CreateMissionInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		m, err := s.Core.CreateMission(r.Context(), in)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, m)
	})
	s.Mux.HandleFunc("GET /api/missions/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		m, err := s.Core.Store.GetMission(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "mission not found"})
			return
		}
		tasks, _ := s.Core.Store.ListTasks(r.Context(), id)
		if tasks == nil {
			tasks = []store.Task{}
		}
		edges, _ := s.Core.Store.ListEdges(r.Context(), id)
		if edges == nil {
			edges = []store.Edge{}
		}
		runs, _ := s.Core.Store.ListRuns(r.Context(), id)
		if runs == nil {
			runs = []store.Run{}
		}
		escs, _ := s.Core.Store.ListEscalations(r.Context(), id)
		if escs == nil {
			escs = []store.Escalation{}
		}
		stats, _ := s.Core.Store.ComputeEfficiency(r.Context(), id)
		writeJSON(w, http.StatusOK, map[string]any{
			"mission":     m,
			"tasks":       tasks,
			"edges":       edges,
			"runs":        runs,
			"escalations": escs,
			"efficiency":  stats,
		})
	})
	s.Mux.HandleFunc("GET /api/missions/{id}/events", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		evs, err := s.Core.Store.ListEventsSince(r.Context(), id, 0, 500)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if evs == nil {
			evs = []store.Event{}
		}
		writeJSON(w, http.StatusOK, evs)
	})
	s.Mux.HandleFunc("GET /api/missions/{id}/questions", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		qs, err := s.Core.Store.ListQuestions(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if qs == nil {
			qs = []store.AgentQuestion{}
		}
		writeJSON(w, http.StatusOK, qs)
	})
	s.Mux.HandleFunc("POST /api/missions/{id}/tick", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		go func() {
			if err := s.Core.TickMission(context.Background(), id); err != nil {
				s.Core.Logger.Warn("manual tick failed", "mission", id, "err", err)
			}
		}()
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "ticked"})
	})
	s.Mux.HandleFunc("POST /api/missions/{id}/tasks/{taskID}/retry", func(w http.ResponseWriter, r *http.Request) {
		missionID := r.PathValue("id")
		taskID := r.PathValue("taskID")
		if err := s.Core.RetryTask(r.Context(), missionID, taskID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "queued"})
	})
	s.Mux.HandleFunc("GET /api/missions/{id}/variants", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		m, err := s.Core.Store.GetMission(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "mission not found"})
			return
		}
		dir := filepath.Join(m.VaultPath, "30-design", m.ID+"-variants")
		entries, err := os.ReadDir(dir)
		type variantFile struct {
			Name string `json:"name"`
			Kind string `json:"kind"` // html | png
			URL  string `json:"url"`
		}
		files := []variantFile{}
		if err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				ext := strings.ToLower(filepath.Ext(e.Name()))
				if ext != ".html" && ext != ".png" {
					continue
				}
				var ver int64
				if fi, err := e.Info(); err == nil {
					ver = fi.ModTime().Unix()
				}
				files = append(files, variantFile{
					Name: e.Name(),
					Kind: strings.TrimPrefix(ext, "."),
					URL:  fmt.Sprintf("/api/missions/%s/variants/%s?v=%d", m.ID, e.Name(), ver),
				})
			}
		}
		writeJSON(w, http.StatusOK, files)
	})
	s.Mux.HandleFunc("GET /api/missions/{id}/variants/{file}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		file := filepath.Base(r.PathValue("file"))
		if file == "." || file == ".." || strings.Contains(file, "/") {
			http.Error(w, "invalid file", http.StatusBadRequest)
			return
		}
		m, err := s.Core.Store.GetMission(r.Context(), id)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		target := filepath.Join(m.VaultPath, "30-design", m.ID+"-variants", file)
		ext := strings.ToLower(filepath.Ext(file))
		if ext == ".html" {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self' 'unsafe-inline' https:; script-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data: https:;")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		} else if ext == ".png" {
			w.Header().Set("Content-Type", "image/png")
		}
		f, err := os.Open(target)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, file, info.ModTime(), f)
	})

	s.Mux.HandleFunc("POST /api/escalations/{id}/resolve", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body struct {
			Resolution string `json:"resolution"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		esc, err := s.Core.ResolveEscalation(r.Context(), id, body.Resolution)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, esc)
	})

	s.Mux.HandleFunc("GET /api/vault/notes", func(w http.ResponseWriter, r *http.Request) {
		missionID := r.URL.Query().Get("mission_id")
		notes, err := s.Core.Store.ListNotes(r.Context(), missionID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if notes == nil {
			notes = []store.NoteIndex{}
		}
		writeJSON(w, http.StatusOK, notes)
	})
	s.Mux.HandleFunc("GET /api/vault/note", func(w http.ResponseWriter, r *http.Request) {
		reqPath := r.URL.Query().Get("path")
		if reqPath == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path is required"})
			return
		}
		absTarget, err := filepath.Abs(reqPath)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid path"})
			return
		}
		allowed := []string{s.VaultPath}
		if projs, err := s.Core.Store.ListProjects(r.Context()); err == nil {
			for _, p := range projs {
				allowed = append(allowed, p.VaultPath)
			}
		}
		ok := false
		for _, root := range allowed {
			if root == "" {
				continue
			}
			absRoot, err := filepath.Abs(root)
			if err != nil {
				continue
			}
			rel, err := filepath.Rel(absRoot, absTarget)
			if err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
				ok = true
				break
			}
		}
		if !ok {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "path outside allowed vault directories"})
			return
		}
		raw, err := os.ReadFile(absTarget)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "note not found"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"path": absTarget, "content": string(raw)})
	})
	s.Mux.HandleFunc("POST /api/vault/reindex", func(w http.ResponseWriter, r *http.Request) {
		count, err := vault.IndexVault(r.Context(), s.Core.Store, s.VaultPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"indexed": count})
	})

	s.Mux.HandleFunc("GET /api/telemetry", func(w http.ResponseWriter, r *http.Request) {
		missionID := r.URL.Query().Get("mission_id")
		stats, err := s.Core.Store.ComputeEfficiency(r.Context(), missionID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, stats)
	})

	s.Mux.HandleFunc("GET /api/scheduler/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"paused": s.Core.IsPaused()})
	})
	s.Mux.HandleFunc("POST /api/scheduler/pause", func(w http.ResponseWriter, _ *http.Request) {
		s.Core.SetPaused(true)
		writeJSON(w, http.StatusOK, map[string]any{"paused": true})
	})
	s.Mux.HandleFunc("POST /api/scheduler/resume", func(w http.ResponseWriter, _ *http.Request) {
		s.Core.SetPaused(false)
		writeJSON(w, http.StatusOK, map[string]any{"paused": false})
	})

	s.Mux.HandleFunc("GET /api/runners", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"active":  s.Core.GetRunner().Kind(),
			"runners": runner.ListAvailable(),
		})
	})
	s.Mux.HandleFunc("POST /api/runners/switch", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Kind string `json:"kind"`
			Bin  string `json:"bin,omitempty"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		active, err := s.Core.SwitchRunner(r.Context(), strings.ToLower(strings.TrimSpace(body.Kind)), body.Bin)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"active":  active,
			"runners": runner.ListAvailable(),
		})
	})

	s.Mux.HandleFunc("GET /api/events/stream", s.handleSSE)

	// Serve built React workbench (web/dist) when present.
	distDir := filepath.Join(filepath.Dir(s.VaultPath), "web", "dist")
	if info, err := os.Stat(distDir); err == nil && info.IsDir() {
		fs := http.FileServer(http.Dir(distDir))
		s.Mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			target := filepath.Join(distDir, filepath.Clean(r.URL.Path))
			if st, err := os.Stat(target); err == nil && !st.IsDir() {
				fs.ServeHTTP(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
		})
	}
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, unsub := s.Core.Subscribe()
	defer unsub()

	_, _ = fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			data, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.ID, ev.Kind, data)
			flusher.Flush()
		}
	}
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		// Require custom header on mutating API requests to block simple CSRF.
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("X-Loom") != "1" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "missing X-Loom: 1 header"})
				return
			}
		}
		if s.Token != "" {
			got := r.Header.Get("Authorization")
			want := "Bearer " + s.Token
			if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func classifyOutput(relSlash, ext string) string {
	low := strings.ToLower(relSlash)
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".svg", ".figcraft", ".html":
		return "design"
	case ".md", ".txt", ".pdf", ".docx":
		return "docs"
	}
	if strings.Contains(low, "vault/30-design/") {
		return "design"
	}
	if strings.Contains(low, "vault/") || strings.HasPrefix(low, "docs/") {
		return "docs"
	}
	return "code"
}

var _ = store.Event{}
