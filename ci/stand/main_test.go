// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestPins(t *testing.T) {
	compiler, antt, err := pins(manifest)
	if err != nil || compiler == antt {
		t.Fatalf("invalid compiler manifest: %v", err)
	}
	for _, bad := range []string{
		"", manifest + "extra\n", manifest[1:], strings.ReplaceAll(manifest, compiler, strings.Repeat("x", 64)),
		strings.ReplaceAll(manifest, "rattle/build", "../build"), strings.ReplaceAll(manifest, antt, compiler),
	} {
		if _, _, err := pins(bad); err == nil {
			t.Fatal("accepted malformed manifest", bad)
		}
	}
}

func TestCommands(t *testing.T) {
	for _, script := range []string{ns, pre + full, pre + proofs, pre + verified, pre + backend} {
		if out, err := exec.Command("bash", "-n", "-c", script).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if strings.Contains(script, "bootstrap.sh") {
			t.Fatal("stand CI cannot bootstrap")
		}
	}
	for _, cmd := range []string{full, proofs, verified} {
		for _, flag := range []string{"--repository_disable_download", "--lockfile_mode=error"} {
			if !strings.Contains(cmd, flag) {
				t.Fatalf("%s missing %s", cmd, flag)
			}
		}
	}
	if !strings.Contains(backend, "KERNEL=both") || !strings.Contains(backend, "axioms: none") {
		t.Fatal("backend proof check missing")
	}
}
