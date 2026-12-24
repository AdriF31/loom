package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"loom/internal/api"
	"loom/internal/core"
	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
	"loom/internal/vault"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7878", "listen address")
	root := flag.String("root", ".", "loom repository root")
	dbPath := flag.String("db", "", "sqlite database path (default <root>/.loom/loom.db)")
	runnerKind := flag.String("runner", "fake", "cli runner: agy | claude | kiro | fake")
	runnerBin := flag.String("runner-bin", "", "path to runner binary")
	autopilot := flag.Bool("autopilot", true, "run background scheduler loop")
	poll := flag.Duration("poll", 3*time.Second, "scheduler poll interval")
	projectsDir := flag.String("projects-dir", core.DefaultProjectsDir(), "directory where Loom projects are created (default ~/loom-projects)")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	token := os.Getenv("LOOM_TOKEN")
	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		logger.Error("invalid listen address", "addr", *addr, "err", err)
		os.Exit(1)
	}
	if ip := net.ParseIP(host); (ip == nil || !ip.IsLoopback()) && token == "" {
		logger.Error("refusing non-loopback listen without LOOM_TOKEN", "addr", *addr)
		os.Exit(1)
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		logger.Error("resolve root failed", "err", err)
		os.Exit(1)
	}
	if *dbPath == "" {
		*dbPath = filepath.Join(absRoot, ".loom", "loom.db")
	}
	vaultDir := filepath.Join(absRoot, "vault")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, *dbPath)
	if err != nil {
		logger.Error("open store failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()

	reg, err := pack.Load(filepath.Join(absRoot, "packs"), filepath.Join(absRoot, "skills"))
	if err != nil {
		logger.Error("load packs failed", "err", err)
		os.Exit(1)
	}
	indexed, err := vault.IndexVault(ctx, st, vaultDir)
	if err != nil {
		logger.Warn("initial vault index failed", "err", err)
	}

	r, err := runner.NewByKind(*runnerKind, *runnerBin)
	if err != nil {
		logger.Error("init runner failed", "runner", *runnerKind, "err", err)
		os.Exit(1)
	}

	c := core.New(st, reg, r, absRoot, vaultDir, logger)
	c.SetProjectsDir(*projectsDir)
	if recovered, err := st.RecoverRunningTasks(ctx); err == nil && recovered > 0 {
		logger.Info("recovered orphaned running tasks", "count", recovered)
	}
	synced := c.SyncAllProjects(ctx)
	if *autopilot {
		go c.StartLoop(ctx, *poll)
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.NewServer(c, token, vaultDir).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("loom daemon started", "addr", *addr, "packs", len(reg.Packs), "skills", len(reg.Skills), "projects_synced", synced, "notes_indexed", indexed, "runner", r.Kind())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown error", "err", err)
	}
	fmt.Println("loom stopped cleanly")
}
