// SPDX-License-Identifier: Apache-2.0

// Compare a copied, single-theorem directory with a separately pinned snapshot.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func snapshot(root string) ([]byte, error) {
	if root == "" || root != filepath.Clean(root) {
		return nil, fmt.Errorf("expected a clean directory path")
	}
	var manifest bytes.Buffer
	var sources, proofs int
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if path == root || !info.Mode().IsRegular() {
			return fmt.Errorf("expected a directory of regular files, found %q", path)
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if strings.ContainsAny(name, "\\\r\n") {
			return fmt.Errorf("unsupported manifest path %q", name)
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		h := sha256.New()
		n, readErr := io.Copy(h, f)
		closeErr := f.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		if n != info.Size() {
			return fmt.Errorf("size changed while reading %q", name)
		}
		switch filepath.Ext(name) {
		case ".rt", ".rs":
			if n > 0 {
				sources++
			}
		case ".theorem":
			if n == 0 {
				return fmt.Errorf("empty theorem %q", name)
			}
			proofs++
		}
		fmt.Fprintf(&manifest, "%x  %s\n", h.Sum(nil), name)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if proofs != 1 || sources == 0 {
		return nil, fmt.Errorf("need exactly one theorem and at least one nonempty Rattle source")
	}
	return manifest.Bytes(), nil
}

func run(args []string, out io.Writer) error {
	switch {
	case len(args) == 2 && args[0] == "snapshot":
		b, err := snapshot(args[1])
		if err != nil {
			return err
		}
		_, err = out.Write(b)
		return err
	case len(args) == 3 && args[0] == "check":
		b, err := snapshot(args[1])
		if err != nil {
			return err
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != args[2] {
			return fmt.Errorf("proof or sources differ from the trusted snapshot")
		}
		return nil
	default:
		return fmt.Errorf("usage: proof-sources snapshot DIR | proof-sources check DIR MANIFEST_SHA256")
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
