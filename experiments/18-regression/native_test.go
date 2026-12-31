//go:build stand && nativeabi

// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Materialize a pinned tree into an empty worktree. Never write the
// operator's index or pick up build outputs from another checkout.
func checkout(t *testing.T, repo, tree string) string {
	t.Helper()
	root := t.TempDir()
	index := filepath.Join(t.TempDir(), "index")
	for _, args := range [][]string{{"read-tree", tree}, {"checkout-index", "--all"}} {
		cmd := exec.Command("git", append([]string{"--git-dir=" + repo, "--work-tree=" + root}, args...)...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+index, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return filepath.Join(root, "rattle")
}

func TestNativeCompatibility(t *testing.T) {
	repo, cache := os.Getenv("SOURCE_GIT_DIR"), os.Getenv("BAZEL_REPO_CACHE")
	if !filepath.IsAbs(repo) || !filepath.IsAbs(cache) {
		t.Fatal("set SOURCE_GIT_DIR and BAZEL_REPO_CACHE to absolute directories")
	}
	for _, c := range compilers(t) {
		t.Run(c.name, func(t *testing.T) {
			tree := "9493ee9075eac51400db09d3dbdb5c37357a0a0f"
			if c.name == "RC2" {
				tree = "0910be818f0d294300395cfba2a0c40d577af4f7"
			}
			dir := checkout(t, repo, tree)
			if err := os.Mkdir(filepath.Join(dir, "build"), 0700); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(dir, "build/rattle")
			if err := exec.Command("cp", "--", c.binary, dest).Run(); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
			defer cancel()
			outputRoot := t.TempDir()
			// Bazel seals tree artifacts such as core.theorem.cache.
			// Restore directory access before TempDir removes this sandbox.
			t.Cleanup(func() {
				if err := allowRemoval(outputRoot); err != nil {
					t.Error(err)
				}
			})
			cmd := exec.CommandContext(ctx, "bazel", "--batch", "--nosystem_rc", "--nohome_rc",
				"--output_user_root="+outputRoot, "test", "--define", "checked=off",
				"--lockfile_mode=error", "--repository_disable_download", "--repository_cache="+cache,
				"--jobs=6", "--nocache_test_results", "--noshow_progress",
				"//tests/first_programs/bank:bank_test",
				"//tests/ffi/transparent:transparent_test",
				"//tests/ffi/values:values_test")
			cmd.Dir = dir
			cmd.WaitDelay = 5 * time.Second
			out, err := cmd.CombinedOutput()
			t.Logf("tree %s\n%s", tree, out)
			if err != nil || !strings.Contains(string(out), "Executed 3 out of 3 tests: 3 tests pass.") {
				t.Fatalf("expected three fresh native results, got %v", err)
			}
			for _, path := range []string{dest, filepath.Join(dir, "bazel-bin/rattle")} {
				if err := exec.Command("cmp", "--", c.binary, path).Run(); err != nil {
					t.Fatalf("compiler identity check for %s: %v", path, err)
				}
			}
		})
	}
}
