package api_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"loom/internal/api"
	"loom/internal/core"
	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
)

func TestAPIAuthAndMissionEndpoints(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	root := filepath.Join("..", "..")
	reg, err := pack.Load(filepath.Join(root, "packs"), filepath.Join(root, "skills"))
	if err != nil {
		t.Fatalf("load packs: %v", err)
	}
	c := core.New(st, reg, &runner.FakeRunner{}, t.TempDir(), t.TempDir(), nil)
	h := api.NewServer(c, "secret-tok", t.TempDir()).Handler()

	// Health check bypasses auth.
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rw.Code)
	}

	// Mutating request without X-Loom header rejected.
	body := `{"title":"Demo","pack_id":"market-research","goal":"Check competitors"}`
	req = httptest.NewRequest(http.MethodPost, "/api/missions", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer secret-tok")
	rw = httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusForbidden {
		t.Fatalf("missing X-Loom expected 403, got %d", rw.Code)
	}

	// Mutating request without Bearer token rejected.
	req = httptest.NewRequest(http.MethodPost, "/api/missions", bytes.NewBufferString(body))
	req.Header.Set("X-Loom", "1")
	rw = httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusUnauthorized {
		t.Fatalf("missing token expected 401, got %d", rw.Code)
	}

	// Valid request succeeds.
	req = httptest.NewRequest(http.MethodPost, "/api/missions", bytes.NewBufferString(body))
	req.Header.Set("X-Loom", "1")
	req.Header.Set("Authorization", "Bearer secret-tok")
	rw = httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusCreated {
		t.Fatalf("POST /api/missions expected 201, got %d (%s)", rw.Code, rw.Body.String())
	}

	// Runner list endpoint responds.
	req = httptest.NewRequest(http.MethodGet, "/api/runners", nil)
	req.Header.Set("Authorization", "Bearer secret-tok")
	rw = httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusOK {
		t.Fatalf("GET /api/runners expected 200, got %d", rw.Code)
	}

	// Hot-swap back to fake succeeds seamlessly.
	req = httptest.NewRequest(http.MethodPost, "/api/runners/switch", bytes.NewBufferString(`{"kind":"fake"}`))
	req.Header.Set("X-Loom", "1")
	req.Header.Set("Authorization", "Bearer secret-tok")
	rw = httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Code != http.StatusOK {
		t.Fatalf("POST /api/runners/switch expected 200, got %d (%s)", rw.Code, rw.Body.String())
	}
}
