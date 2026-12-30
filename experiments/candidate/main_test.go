// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStage(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		s, err := git(dir, nil, args...)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	write := func(path, s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	write(filepath.Join(dir, "item"), "before\n")
	write(filepath.Join(dir, ".gitignore"), "build/\n")
	run("add", ".")
	run("-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "fixture")
	base := run("rev-parse", "HEAD")
	patch := filepath.Join(t.TempDir(), "change.patch")
	write(patch, "--- a/item\n+++ b/item\n@@ -1 +1 @@\n-before\n+after\n")
	run("apply", "--index", patch)
	want := run("write-tree")
	run("restore", "--source=HEAD", "--staged", "--worktree", "item")
	changes := []change{{patch, want}}
	refuse := func(base string, edits []change, reason string) {
		t.Helper()
		if tree, err := stage(dir, base, edits); tree != "" || err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected %q, got %q and %v", reason, tree, err)
		}
	}
	refuse(upstream, changes, "fresh checkout")
	build := filepath.Join(dir, "build")
	if err := os.Mkdir(build, 0700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(build, "stale"), "old")
	refuse(base, changes, "fresh checkout")
	if err := os.Remove(filepath.Join(build, "stale")); err != nil {
		t.Fatal(err)
	}
	refuse(base, []change{{patch, "incorrect"}}, "unexpected source tree")
	refuse(base, changes, "fresh checkout")
	run("restore", "--source=HEAD", "--staged", "--worktree", "item")
	if got, err := stage(dir, base, changes); err != nil || got != want {
		t.Fatalf("got %q and %v, want %q", got, err, want)
	}
	if run("rev-parse", "HEAD") != base || run("diff", "--cached", "--name-only") != "item" {
		t.Fatal("expected only an index and worktree change")
	}
}
