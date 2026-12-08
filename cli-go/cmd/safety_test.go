package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// Every command whose verb writes to Linear must be annotated mutates=true so
// --read-only blocks it before any request is sent.
func TestWriteVerbsAreAnnotatedMutating(t *testing.T) {
	writeVerbs := map[string]bool{
		"add": true, "archive": true, "assign": true, "attach": true, "backlog": true, "cancel": true,
		"comment": true, "create": true, "delete": true, "detach": true, "done": true, "link": true,
		"move": true, "read": true, "relate": true, "remove": true, "resolve": true, "set": true,
		"start": true, "subscribe": true, "unarchive": true, "unread": true, "unrelate": true,
		"unresolve": true, "unsubscribe": true, "update": true,
	}
	localOnly := map[string]bool{"linear update": true, "linear config set": true, "linear commands resolve": true}
	var walk func(*cobra.Command)
	walk = func(parent *cobra.Command) {
		for _, c := range parent.Commands() {
			if c.Runnable() && c.Annotations[groupDispatcherKey] != "true" {
				verb := strings.Fields(c.Use)[0]
				ann := c.Annotations["mutates"]
				if writeVerbs[verb] && ann != "true" && !localOnly[c.CommandPath()] {
					t.Errorf("%q writes but is not annotated mutates=true", c.CommandPath())
				}
				if !writeVerbs[verb] && ann == "true" && verb != "api" {
					t.Logf("note: %q is mutating with a read-sounding verb", c.CommandPath())
				}
			}
			walk(c)
		}
	}
	walk(rootCmd)
}

func TestIssueRefForms(t *testing.T) {
	for in, want := range map[string]string{
		"ENG-123": "ENG-123",
		"eng-7":   "ENG-7",
		"https://linear.app/acme/issue/ENG-9/fix-the-thing": "ENG-9",
		"0b6d1c2a-1111-2222-3333-444455556666":              "0b6d1c2a-1111-2222-3333-444455556666",
	} {
		got, err := issueRef([]string{in})
		if err != nil || got != want {
			t.Errorf("issueRef(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := issueRef([]string{"not an issue"}); err == nil {
		t.Error("garbage accepted as an issue")
	}
}

func TestSinceAndPriorityParsing(t *testing.T) {
	for _, ok := range []string{"24h", "7d", "2w", "3m", "2026-01-31"} {
		if _, err := sinceTime(ok); err != nil {
			t.Errorf("sinceTime(%q): %v", ok, err)
		}
	}
	if _, err := sinceTime("yesterday"); err == nil {
		t.Error("sinceTime accepted junk")
	}
	for in, want := range map[string]int{"urgent": 1, "High": 2, "normal": 3, "low": 4, "none": 0, "2": 2} {
		if got, err := parsePriority(in); err != nil || got != want {
			t.Errorf("parsePriority(%q) = %d, %v", in, got, err)
		}
	}
	if got := typedValue("42"); got != int64(42) {
		t.Errorf("typedValue(42) = %#v", got)
	}
	if got := typedValue(":42"); got != "42" {
		t.Errorf("typedValue(:42) = %#v", got)
	}
}
