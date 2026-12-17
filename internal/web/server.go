package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"g502-xbox/internal/evdev"
	"g502-xbox/internal/mapper"
	"g502-xbox/internal/profile"
	"g502-xbox/internal/xbox"
)

//go:embed static/*
var staticFiles embed.FS

// Server serves the desktop web UI and REST/SSE API for remapping.
type Server struct {
	engine *mapper.Engine
	store  *profile.Store
	mux    *http.ServeMux
}

// NewServer builds an HTTP handler wired to engine and store.
func NewServer(engine *mapper.Engine, store *profile.Store) *Server {
	s := &Server{
		engine: engine,
		store:  store,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/bootstrap", s.handleBootstrap)
	s.mux.HandleFunc("GET /api/devices", s.handleDevices)
	s.mux.HandleFunc("POST /api/start", s.handleStart)
	s.mux.HandleFunc("POST /api/stop", s.handleStop)
	s.mux.HandleFunc("POST /api/grab", s.handleGrab)
	s.mux.HandleFunc("GET /api/profiles", s.handleListProfiles)
	s.mux.HandleFunc("POST /api/profiles", s.handleSaveProfile)
	s.mux.HandleFunc("POST /api/profiles/activate", s.handleActivateProfile)
	s.mux.HandleFunc("DELETE /api/profiles/{id}", s.handleDeleteProfile)
	s.mux.HandleFunc("POST /api/learn", s.handleLearn)
	s.mux.HandleFunc("POST /api/learn/cancel", s.handleLearnCancel)
	s.mux.HandleFunc("POST /api/simulate/input", s.handleSimInput)
	s.mux.HandleFunc("POST /api/simulate/motion", s.handleSimMotion)
	s.mux.HandleFunc("GET /api/events", s.handleSSE)

	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	s.mux.Handle("/", fileServer)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, err error) {
	msg := "unknown error"
	if err != nil {
		msg = err.Error()
	}
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	devs, _ := evdev.DiscoverDevices()
	uinputOK, uinputMsg := xbox.UInputStatus()

	writeJSON(w, http.StatusOK, map[string]any{
		"os":            runtime.GOOS,
		"uinputOk":      uinputOK,
		"uinputMessage": uinputMsg,
		"profileDir":    s.store.Dir(),
		"devices":       devs,
		"g502Controls":  evdev.G502Controls,
		"xboxControls":  xbox.Controls,
		"profiles":      s.store.List(),
		"activeProfile": s.engine.Profile(),
		"status":        s.engine.Snapshot(),
		"recentLogs":    s.engine.RecentLogs(),
	})
}

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
	devs, err := evdev.DiscoverDevices()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	uinputOK, uinputMsg := xbox.UInputStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"devices":       devs,
		"uinputOk":      uinputOK,
		"uinputMessage": uinputMsg,
	})
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Devices  []string `json:"devices"`
		Simulate bool     `json:"simulate"`
		Grab     bool     `json:"grab"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}

	if err := s.engine.Start(req.Devices, req.Simulate, req.Grab); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Snapshot())
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if err := s.engine.Stop(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Snapshot())
}

func (s *Server) handleGrab(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Grab bool `json:"grab"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}
	if err := s.engine.SetGrab(req.Grab); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Snapshot())
}

func (s *Server) handleListProfiles(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"profiles":      s.store.List(),
		"activeProfile": s.engine.Profile(),
	})
}

func (s *Server) handleSaveProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Profile  profile.Profile `json:"profile"`
		Activate bool            `json:"activate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}

	saved, err := s.store.Save(req.Profile)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if req.Activate || s.engine.Profile().ID == saved.ID {
		if err := s.engine.SetProfile(saved); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"profile":       saved,
		"profiles":      s.store.List(),
		"activeProfile": s.engine.Profile(),
	})
}

func (s *Server) handleActivateProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}
	p, ok := s.store.Get(strings.TrimSpace(req.ID))
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("profile %q not found", req.ID))
		return
	}
	if err := s.engine.SetProfile(p); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"activeProfile": s.engine.Profile(),
		"status":        s.engine.Snapshot(),
	})
}

func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	reset, err := s.store.Delete(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	// If deleted active profile, switch to default or reloaded built-in.
	if s.engine.Profile().ID == id {
		if p, ok := s.store.Get(id); ok {
			_ = s.engine.SetProfile(p)
		} else {
			list := s.store.List()
			if len(list) > 0 {
				_ = s.engine.SetProfile(list[0])
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"reset":         reset,
		"profiles":      s.store.List(),
		"activeProfile": s.engine.Profile(),
	})
}

func (s *Server) handleLearn(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	inputID, err := s.engine.LearnNext(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			writeError(w, http.StatusRequestTimeout, errors.New("timed out waiting for button press"))
			return
		}
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"input": inputID,
		"label": evdev.FriendlyInputLabel(inputID),
	})
}

func (s *Server) handleLearnCancel(w http.ResponseWriter, r *http.Request) {
	s.engine.CancelLearn()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSimInput(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Input   string `json:"input"`
		Pressed bool   `json:"pressed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}
	if err := s.engine.InjectInput(strings.ToUpper(strings.TrimSpace(req.Input)), req.Pressed); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSimMotion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DX int32 `json:"dx"`
		DY int32 `json:"dy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}
	if err := s.engine.InjectMotion(req.DX, req.DY); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, errors.New("streaming unsupported"))
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsub := s.engine.Subscribe()
	defer unsub()

	keepAlive := time.NewTicker(15 * time.Second)
	defer keepAlive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepAlive.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case msg, ok := <-ch:
			if !ok {
				return
			}
			data, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

// OpenBrowser opens url in the user's desktop default browser (best-effort, non-blocking).
func OpenBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	_ = cmd.Start()
}
