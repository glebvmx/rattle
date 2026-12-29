// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, root, name, value string) {
	t.Helper()
	path := filepath.Join(root, name)
	must(t, os.MkdirAll(filepath.Dir(path), 0700))
	must(t, os.WriteFile(path, []byte(value), 0600))
}

// Opaque bytes exercise inventory comparison only. No compiler is invoked.
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, "src/part.rt", "part")
	put(t, root, "src/main.rt", "main")
	put(t, root, "app.theorem", "theorem")
	put(t, root, "specs/Lib.antt", "spec")
	put(t, root, "proofs/Lib.antt", "proof")
	put(t, root, "extra input.txt", "data")
	return root
}

func TestCopiedInputs(t *testing.T) {
	original := fixture(t)
	var b bytes.Buffer
	must(t, run([]string{"snapshot", original}, &b))
	var expected bytes.Buffer
	for _, f := range [][2]string{
		{"app.theorem", "theorem"}, {"extra input.txt", "data"},
		{"proofs/Lib.antt", "proof"}, {"specs/Lib.antt", "spec"},
		{"src/main.rt", "main"}, {"src/part.rt", "part"},
	} {
		fmt.Fprintf(&expected, "%x  %s\n", sha256.Sum256([]byte(f[1])), f[0])
	}
	if b.String() != expected.String() {
		t.Fatalf("unexpected inventory %q", b.String())
	}
	pin := fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))
	check := func(dir string) error { return run([]string{"check", dir, pin}, io.Discard) }
	must(t, check(fixture(t)))
	for _, tc := range []struct{ name, path, value string }{
		{"source", "src/main.rt", "edit"},
		{"module", "src/part.rt", "edits"},
		{"theorem", "app.theorem", "other"},
		{"spec", "specs/Lib.antt", "edit"},
		{"proof", "proofs/Lib.antt", "edit"},
		{"extra input", "extra input.txt", "edit"},
		{"second source", "src/part.rs", "part"},
		{"second module", "src/part/mod.rt", "part"},
		{"absent module", "src/part.rt", ""},
		{"absent spec", "specs/Lib.antt", ""},
		{"absent proof", "app.theorem", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := fixture(t)
			if tc.value == "" {
				must(t, os.Remove(filepath.Join(dir, tc.path)))
			} else {
				put(t, dir, tc.path, tc.value)
			}
			if err := check(dir); err == nil {
				t.Fatal("changed copy accepted")
			}
			must(t, check(original))
		})
	}
	if err := run([]string{"check", original, "bad pin"}, io.Discard); err == nil {
		t.Fatal("accepted the wrong manifest digest")
	}
}

func TestRefuseIncompleteOrAmbiguousSnapshot(t *testing.T) {
	refuse := func(root string) {
		t.Helper()
		var out bytes.Buffer
		if err := run([]string{"snapshot", root}, &out); err == nil || out.Len() != 0 {
			t.Fatal("expected an error without a partial manifest")
		}
	}
	dir := t.TempDir()
	put(t, dir, "app.theorem", "proof")
	refuse(dir)
	put(t, dir, "src/lib.rs", "library")
	_, err := snapshot(dir)
	must(t, err)
	extra := fixture(t)
	put(t, extra, "other.theorem", "second")
	refuse(extra)
	for _, name := range []string{"app.theorem", "line\nbreak.rt", "back\\slash.rt"} {
		dir := fixture(t)
		put(t, dir, name, "")
		refuse(dir)
	}
	link := filepath.Join(t.TempDir(), "copy")
	must(t, os.Symlink(dir, link))
	refuse(link)
	must(t, os.Symlink(dir, filepath.Join(dir, "external")))
	refuse(dir)
}
