// Package recent remembers resources this CLI created in the last few minutes
// (name -> id). Linear's filtered list queries can miss a new resource for
// several seconds after it is created, while fetching it by id is always
// current, so a command that refers to something just created by name (a
// script creating a project, then issues in it) looks here first.
package recent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/google/renameio/v2"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
)

// TTL is how long a created resource is remembered.
const TTL = 10 * time.Minute

// Entry is one remembered resource. Scope identifies the workspace login,
// Kind the resource type ("project", "label", "milestone:<project id>").
type Entry struct {
	Scope  string `json:"scope"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	ID     string `json:"id"`
	TeamID string `json:"team_id,omitempty"`
	At     int64  `json:"at"`
}

func path() string { return filepath.Join(config.ConfigDir(), "recent.json") }

func load() []Entry {
	data, err := os.ReadFile(path())
	if err != nil {
		return nil
	}
	var entries []Entry
	if json.Unmarshal(data, &entries) != nil {
		return nil
	}
	cutoff := time.Now().Add(-TTL).Unix()
	kept := entries[:0]
	for _, e := range entries {
		if e.At >= cutoff {
			kept = append(kept, e)
		}
	}
	return kept
}

// Add remembers a created resource. Failures are ignored: this is only a hint.
func Add(e Entry) {
	if e.Scope == "" || e.ID == "" || e.Name == "" {
		return
	}
	if os.MkdirAll(config.ConfigDir(), 0o700) != nil {
		return
	}
	lock := flock.New(path() + ".lock")
	if lock.Lock() != nil {
		return
	}
	defer lock.Unlock()
	e.At = time.Now().Unix()
	entries := append(load(), e)
	if data, err := json.Marshal(entries); err == nil {
		_ = renameio.WriteFile(path(), data, 0o600)
	}
}

// Lookup returns remembered resources of kind named name (case-insensitive),
// newest first. An empty scope matches nothing.
func Lookup(scope, kind, name string) []Entry {
	if scope == "" {
		return nil
	}
	var out []Entry
	entries := load()
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e.Scope == scope && e.Kind == kind && strings.EqualFold(e.Name, name) {
			out = append(out, e)
		}
	}
	return out
}
