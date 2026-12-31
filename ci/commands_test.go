// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerCommands(t *testing.T) {
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatal(err)
	}
	// The bootstrap output is deliberately absent from public checkouts.
	for name, want := range map[string]string{
		"rattler": "../rattle/build/rattle",
		"rattle":  "rattler",
	} {
		path := filepath.Join(strings.TrimSuffix(string(root), "\n"), "bin", name)
		got, err := os.Readlink(path)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s points to %q, want %q", path, got, want)
		}
	}
}
