package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var idSafeRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// SanitizeID turns an arbitrary name or ID into a filesystem-safe slug.
func SanitizeID(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = idSafeRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-_")
	if s == "" {
		return "custom-profile"
	}
	return s
}

// Store persists remapping profiles as JSON files alongside built-in presets.
type Store struct {
	mu       sync.RWMutex
	dir      string
	builtIns map[string]Profile
	profiles map[string]Profile
}

// DefaultDir returns ~/.config/g502-xbox/profiles (or OS config dir equivalent).
func DefaultDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "g502-xbox", "profiles")
}

// NewStore initializes a Store using dir (or DefaultDir if empty) and loads saved profiles.
func NewStore(dir string) (*Store, error) {
	if dir == "" {
		dir = DefaultDir()
	}
	s := &Store{
		dir:      dir,
		builtIns: make(map[string]Profile),
		profiles: make(map[string]Profile),
	}

	for _, p := range BuiltInPresets() {
		s.builtIns[p.ID] = p.Clone()
		s.profiles[p.ID] = p.Clone()
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		// Non-fatal if read-only; keep built-ins available.
		return s, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return s, nil
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var p Profile
		if err := json.Unmarshal(data, &p); err != nil {
			continue
		}
		p.Normalize()
		if err := p.Validate(); err != nil {
			continue
		}
		if _, isBuiltIn := s.builtIns[p.ID]; isBuiltIn {
			p.BuiltIn = true
		}
		s.profiles[p.ID] = p
	}
	return s, nil
}

// Dir returns the profile storage directory.
func (s *Store) Dir() string {
	return s.dir
}

// List returns all profiles sorted with built-ins first, then alphabetically by name.
func (s *Store) List() []Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Profile, 0, len(s.profiles))
	for _, p := range s.profiles {
		out = append(out, p.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].BuiltIn != out[j].BuiltIn {
			return out[i].BuiltIn
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// Get returns a copy of the profile with the given ID.
func (s *Store) Get(id string) (Profile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.profiles[id]
	if !ok {
		return Profile{}, false
	}
	return p.Clone(), true
}

// Save validates and persists a profile to disk.
func (s *Store) Save(p Profile) (Profile, error) {
	if p.ID == "" {
		p.ID = SanitizeID(p.Name)
	} else {
		p.ID = SanitizeID(p.ID)
	}
	p.Normalize()
	if err := p.Validate(); err != nil {
		return Profile{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, isBuiltIn := s.builtIns[p.ID]; isBuiltIn {
		p.BuiltIn = true
	} else {
		p.BuiltIn = false
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return Profile{}, fmt.Errorf("create profile dir: %w", err)
	}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return Profile{}, fmt.Errorf("marshal profile: %w", err)
	}

	path := filepath.Join(s.dir, p.ID+".json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return Profile{}, fmt.Errorf("write profile %s: %w", path, err)
	}

	s.profiles[p.ID] = p.Clone()
	return p.Clone(), nil
}

// Delete removes a custom profile, or resets a built-in profile back to its factory defaults.
func (s *Store) Delete(id string) (reset bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.profiles[id]; !ok {
		return false, fmt.Errorf("profile %q not found", id)
	}

	path := filepath.Join(s.dir, SanitizeID(id)+".json")
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}

	if def, isBuiltIn := s.builtIns[id]; isBuiltIn {
		s.profiles[id] = def.Clone()
		return true, nil
	}

	delete(s.profiles, id)
	return false, nil
}
