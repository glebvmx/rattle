// SPDX-License-Identifier: Apache-2.0

// Compare the two AnTT project commands on small, known inputs.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const anttSHA256 = "a3e5b8964a827af278d92a51187696cc14af0eaa1f309ee659bd1c45540f8469"

type example struct {
	dir, verdict string
	exit         int
}

var examples = []example{
	{"identity", "accepted", 0},
	{"wrong", "rejected:user", 1},
	{"hole", "rejected:user", 1},
	{"identity", "step-limit", 3},
}

// Only read the project report fields needed for these single-module fixtures.
type report struct {
	Exit    *int `json:"exit_status"`
	Verdict string
	Caught  []json.RawMessage
	Trust   struct {
		Clean   bool
		Assumed []json.RawMessage
	}
	Modules []struct {
		Name          string
		Verdict       string
		KernelChecked bool `json:"kernel_checked"`
		Elaborated    bool `json:"elaborated_this_run"`
		Counts        struct {
			Admitted int
			Holes    *int `json:"with_holes"`
			Axioms   *int
		}
		Declarations []struct {
			Name   string
			Errors []struct{ Kind string }
		} `json:"declaration_reports"`
	}
}

func compare(want example, checkExit, reportExit int, document []byte) error {
	if checkExit != want.exit || reportExit != want.exit {
		return fmt.Errorf("check=%d report=%d, expected both %d", checkExit, reportExit, want.exit)
	}
	var r report
	if err := json.Unmarshal(document, &r); err != nil {
		return fmt.Errorf("missing or malformed project report: %w", err)
	}
	if r.Exit == nil || *r.Exit != reportExit || r.Verdict != want.verdict {
		return fmt.Errorf("inconsistent project report, expected %s and status %d", want.verdict, reportExit)
	}
	if r.Caught == nil || len(r.Caught) != 0 || len(r.Modules) != 1 {
		return fmt.Errorf("expected one module and no caught failures")
	}
	m := r.Modules[0]
	if m.Name != want.dir || m.Verdict != want.verdict {
		return fmt.Errorf("unexpected module %q or verdict %q", m.Name, m.Verdict)
	}
	switch want.verdict {
	case "accepted":
		if !r.Trust.Clean || r.Trust.Assumed == nil || len(r.Trust.Assumed) != 0 ||
			!m.KernelChecked || !m.Elaborated || m.Counts.Admitted != 1 ||
			m.Counts.Holes == nil || *m.Counts.Holes != 0 || m.Counts.Axioms == nil || *m.Counts.Axioms != 0 {
			return fmt.Errorf("expected exactly one kernel-checked declaration without assumptions")
		}
	case "rejected:user":
		if want.dir == "hole" && m.Counts.Holes != nil && *m.Counts.Holes == 1 {
			return nil
		}
		for _, d := range m.Declarations {
			for _, e := range d.Errors {
				if want.dir == "wrong" && d.Name == "keep" && e.Kind == "TypeMismatch" {
					return nil
				}
			}
		}
		return fmt.Errorf("expected refusal for %s was absent", want.dir)
	case "step-limit":
		// This checks the limit diagnostic only. It settles no proof.
	default:
		return fmt.Errorf("unsupported verdict %q", want.verdict)
	}
	return nil
}

func run(antt, command string, ex example) (int, []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := []string{command, "--no-cache", "-j", "1"}
	if ex.verdict == "step-limit" {
		args = append(args, "--step-limit", "1")
	}
	cmd := exec.CommandContext(ctx, antt, append(args, ".")...)
	cmd.Dir = filepath.Join("fixtures", ex.dir)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	failed, exited := err.(*exec.ExitError)
	if ctx.Err() != nil || (err != nil && (!exited || !failed.Exited())) {
		log.Fatalf("%s %s did not complete: %v", ex.dir, command, err)
	}
	return cmd.ProcessState.ExitCode(), out
}

func main() {
	if len(os.Args) != 2 || !filepath.IsAbs(os.Args[1]) {
		log.Fatal("usage: go run main.go /absolute/path/to/control-A/antt")
	}
	antt := os.Args[1]
	f, err := os.Open(antt)
	if err != nil {
		log.Fatal(err)
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	if f.Close() != nil || err != nil || fmt.Sprintf("%x", h.Sum(nil)) != anttSHA256 {
		log.Fatal("cannot verify the AnTT executable against control A")
	}
	for _, ex := range examples {
		checkExit, _ := run(antt, "check", ex)
		reportExit, doc := run(antt, "report", ex)
		if err := compare(ex, checkExit, reportExit, doc); err != nil {
			log.Fatalf("%s: %v", ex.dir, err)
		}
		fmt.Printf("%s check=%d report=%d verdict=%s\n", ex.dir, checkExit, reportExit, ex.verdict)
	}
}
