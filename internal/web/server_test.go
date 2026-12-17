package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"g502-xbox/internal/mapper"
	"g502-xbox/internal/profile"
)

func TestWebServerAPIAndStaticUI(t *testing.T) {
	store, err := profile.NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	initial, _ := store.Get("g502-balanced")
	eng := mapper.NewEngine(initial)
	defer eng.Stop()

	srv := NewServer(eng, store)

	// 1. Static index.html served cleanly
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "G502 Hero") {
		t.Fatalf("GET / unexpected response: code=%d", rec.Code)
	}

	// 2. Bootstrap endpoint returns presets and controls
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/bootstrap", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/bootstrap failed: %d %s", rec.Code, rec.Body.String())
	}
	var boot map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &boot); err != nil {
		t.Fatalf("decode bootstrap: %v", err)
	}
	if boot["activeProfile"] == nil || boot["xboxControls"] == nil || boot["g502Controls"] == nil {
		t.Fatalf("bootstrap missing expected fields: %+v", boot)
	}

	// 3. Start in simulation mode
	startBody := bytes.NewBufferString(`{"simulate":true,"grab":false}`)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/start", startBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/start failed: %d %s", rec.Code, rec.Body.String())
	}

	// 4. Simulate BTN_LEFT press -> verify Xbox A becomes true
	simBody := bytes.NewBufferString(`{"input":"BTN_LEFT","pressed":true}`)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/simulate/input", simBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/simulate/input failed: %d %s", rec.Code, rec.Body.String())
	}

	time.Sleep(40 * time.Millisecond)
	snap := eng.Snapshot()
	if !snap.XboxState.A {
		t.Fatalf("expected Xbox A to be pressed after simulated BTN_LEFT, got %+v", snap.XboxState)
	}

	// 5. Switch active profile to g502-fps
	actBody := bytes.NewBufferString(`{"id":"g502-fps"}`)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/profiles/activate", actBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/profiles/activate failed: %d %s", rec.Code, rec.Body.String())
	}
	if eng.Profile().ID != "g502-fps" {
		t.Fatalf("expected active profile g502-fps, got %s", eng.Profile().ID)
	}

	// 6. Stop remapper
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/stop", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/stop failed: %d", rec.Code)
	}
	if eng.Snapshot().Running {
		t.Fatal("expected engine to be stopped")
	}
}
