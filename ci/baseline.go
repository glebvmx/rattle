// SPDX-License-Identifier: Apache-2.0

// Baseline runs on disposable GitHub-hosted runners with read-only access.
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	source = "3237c1496bb7566637d2bacf51c67d8c984d4e56"
	tag    = "upstream-2026-12-17-3237c1496"
	bundle = "876f402403dff73887087d40722ac24d5296bfe41920ddf827f811916625515f"
	deb    = "172a04715f6b81da1eb25130a6d928dc976da7d3830767499f71b110fd500505"
	binary = "f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0"
	bazel  = "7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c"
	lz4    = "d42e896630e33e1801a043cf2a2ee8f8ef0e593e"
	acl    = "c68d82d55426a178ed811b88ac725fb0710b5180"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func run(dir, name string, args ...string) {
	log.Println(name, strings.Join(args, " "))
	start := time.Now()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stdout, os.Stderr
	check(cmd.Run())
	log.Printf("%s completed in %s", name, time.Since(start))
}

func head(dir, expected string) {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	check(err)
	if strings.TrimSpace(string(out)) != expected {
		log.Fatalf("expected %s, got %s", expected, out)
	}
	log.Println("commit", expected)
}

func verify(file, digest string) {
	f, err := os.Open(file)
	check(err)
	h := sha256.New()
	_, err = io.Copy(h, f)
	check(f.Close())
	check(err)
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != digest {
		log.Fatalf("%s: expected %s, got %s", file, digest, got)
	}
	log.Println(digest, file)
}

func download(file, url, digest string) {
	run(".", "curl", "--proto", "=https", "-fsSL", "-o", file, url)
	verify(file, digest)
}

func consumer(name, pin string) {
	run(".", "git", "init", "-q", name)
	run(name, "git", "fetch", "--depth=1", "https://github.com/glebvmx/"+name+".git", pin)
	run(name, "git", "checkout", "--detach", "FETCH_HEAD")
	head(name, pin)
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("expected integrity, upstream, lz4 or acl")
	}
	suite := os.Args[1]
	switch suite {
	case "integrity":
		head(".", os.Getenv("EXPECTED_SHA"))
		run(".", "git", "merge-base", "--is-ancestor", source, "HEAD")
		run(".", "git", "diff", "--exit-code", source, "HEAD", "--", "antt", "rattle", "skills", "x86-model", "AGENTS.md", "CLAUDE.md", "LICENSE", "NOTICE")
		run(".", "sha256sum", "--strict", "-c", "ci/build-inputs.sha256")
		return
	case "upstream", "lz4", "acl":
	default:
		log.Fatal("unknown suite")
	}

	tmp, err := os.MkdirTemp("", "rattle-")
	check(err)
	check(os.Chdir(tmp))
	download("source.bundle", "https://github.com/glebvmx/rattle/releases/download/"+tag+"/anthropics-rattle.bundle", bundle)
	run(".", "git", "clone", "-q", "-b", "main", "./source.bundle", "source")
	head("source", source)
	run("source", "git", "fsck", "--full", "--strict")
	download("rattle.deb", "https://github.com/glebvmx/rattle-rnd/releases/download/compiler-0.1.0-git3237c1496/rattle_0.1.0%2Bgit3237c1496-1_amd64.deb", deb)
	run(".", "dpkg-deb", "-x", "rattle.deb", "package")
	verify("package/usr/bin/rattle", binary)
	root := filepath.Join(tmp, "source/rattle")
	run(".", "install", "-D", "package/usr/bin/rattle", root+"/build/rattle")
	verify(root+"/build/rattle", binary)
	download("bazel", "https://releases.bazel.build/9.3.1/release/bazel-9.3.1-linux-x86_64", bazel)
	check(os.Chmod("bazel", 0755))
	check(os.Symlink("bazel", "bazelisk"))
	check(os.Setenv("PATH", tmp+":"+os.Getenv("PATH")))
	check(os.Setenv("BAZELISK_VERIFY_SHA256", bazel))
	run(".", "bazel", "--version")
	switch suite {
	case "upstream":
		run(root, "bazel", "test", "--lockfile_mode=error", "//tests/programs/cat:all")
		verify(root+"/bazel-bin/rattle", binary)
	case "lz4":
		const dir = "rattle-rnd"
		consumer(dir, lz4)
		check(os.MkdirAll(dir+"/vendor", 0755))
		check(os.Symlink(root, dir+"/vendor/rattle"))
		run(dir, "bash", "ci/check.sh")
		run(dir, "bazel", "build", "--lockfile_mode=error", "//ci:proofs", "//migration:proofs")
		run(dir, "sha256sum", "--strict", "-c", "delivery/proofs.sha256")
		run(dir, "bazel", "test", "--lockfile_mode=error", "--test_output=errors", "//ci:decode_test")
		verify(dir+"/bazel-bin/external/rattle+/rattle", binary)
	case "acl":
		const dir = "rattle-acl-engine"
		consumer(dir, acl)
		check(os.Setenv("RATTLE_ROOT", root))
		run(dir, "bazel", "fetch", "--override_module=rattle="+root, "//:rattle_net_acl", "//checks:check_acl", "//wire:wire_probe")
		run(dir, "bash", "scripts/verify.sh")
		verify(dir+"/bazel-bin/external/rattle+/rattle", binary)
	}
	verify(root+"/build/rattle", binary)
}
