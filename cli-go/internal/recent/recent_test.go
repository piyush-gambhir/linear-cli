package recent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAddLookupScopedAndExpiring(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	Add(Entry{Scope: "profile:a", Kind: "project", Name: "API v2", ID: "p1"})
	Add(Entry{Scope: "profile:b", Kind: "project", Name: "API v2", ID: "p2"})
	Add(Entry{Scope: "profile:a", Kind: "label", Name: "bug", ID: "l1", TeamID: "t1"})

	if info, err := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "linear-cli", "recent.json")); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("cache file: %v %v", info, err)
	}
	if got := Lookup("profile:a", "project", "api V2"); len(got) != 1 || got[0].ID != "p1" {
		t.Fatalf("lookup = %+v; want p1 only (case-insensitive, scoped)", got)
	}
	if got := Lookup("profile:a", "label", "API v2"); len(got) != 0 {
		t.Fatalf("kinds leaked: %+v", got)
	}

	// entries older than TTL are dropped
	data, _ := os.ReadFile(path())
	var es []Entry
	_ = json.Unmarshal(data, &es)
	for i := range es {
		es[i].At = time.Now().Add(-TTL - time.Minute).Unix()
	}
	data, _ = json.Marshal(es)
	_ = os.WriteFile(path(), data, 0o600)
	if got := Lookup("profile:a", "project", "API v2"); len(got) != 0 {
		t.Fatalf("expired entry returned: %+v", got)
	}
}
