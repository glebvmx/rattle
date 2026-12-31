// SPDX-License-Identifier: Apache-2.0
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCache(t *testing.T) {
	data := []byte("archive")
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	want := map[string]string{hash: "test archive"}
	root := t.TempDir()
	dir := filepath.Join(root, hash)
	file := filepath.Join(dir, "file")
	marker := filepath.Join(dir, "id-"+strings.Repeat("a", 64))
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	reject := func(reason string) {
		t.Helper()
		if err := verify(root, want); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("wanted %q, got %v", reason, err)
		}
	}

	reject("missing")
	must(os.Mkdir(dir, 0700))
	reject("file")
	must(os.WriteFile(file, data, 0600))
	must(verify(root, want))
	must(os.WriteFile(marker, nil, 0600))
	must(verify(root, want))
	must(os.WriteFile(marker, data, 0600))
	reject("unexpected")
	must(os.Remove(marker))
	must(os.WriteFile(file, []byte("changed"), 0600))
	reject("payload SHA-256")
	must(os.WriteFile(file, data, 0600))

	extra := filepath.Join(root, strings.Repeat("b", 64))
	must(os.Mkdir(extra, 0700))
	reject("unexpected cache entry")
	must(os.Remove(extra))
	target := filepath.Join(t.TempDir(), "file")
	must(os.Rename(file, target))
	must(os.Symlink(target, file))
	reject("unexpected entry")
	must(os.Remove(file))
	must(os.Remove(dir))
	must(os.Symlink(filepath.Dir(target), dir))
	reject("unexpected cache entry")

	link := filepath.Join(t.TempDir(), "cache")
	must(os.Symlink(filepath.Dir(target), link))
	if err := verify(link+"/", want); err == nil || !strings.Contains(err.Error(), "cache directory") {
		t.Fatalf("did not reject root symlink: %v", err)
	}
}
