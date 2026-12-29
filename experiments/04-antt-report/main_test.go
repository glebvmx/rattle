// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

const clean = `{"exit_status":0,"verdict":"accepted","caught":[],
 "trust":{"clean":true,"assumed":[]},"modules":[{"name":"identity",
 "verdict":"accepted","kernel_checked":true,"elaborated_this_run":true,
 "counts":{"admitted":1,"with_holes":0,"axioms":0}}]}`

const rejected = `{"exit_status":1,"verdict":"rejected:user","caught":[],
 "modules":[{"name":"wrong","verdict":"rejected:user","declaration_reports":[
 {"name":"keep","errors":[{"kind":"TypeMismatch"}]}]}]}`

const hole = `{"exit_status":1,"verdict":"rejected:user","caught":[],
 "modules":[{"name":"hole","verdict":"rejected:user","counts":{"with_holes":1}}]}`

const limited = `{"exit_status":3,"verdict":"step-limit","caught":[],
 "modules":[{"name":"identity","verdict":"step-limit"}]}`

func TestExpectedResults(t *testing.T) {
	for i, doc := range []string{clean, rejected, hole, limited} {
		ex := examples[i]
		if err := compare(ex, ex.exit, ex.exit, []byte(doc)); err != nil {
			t.Errorf("%s: %v", ex.dir, err)
		}
	}
}

func TestNeverCountAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		name               string
		row, check, report int
		doc                string
	}{
		{"no document", 0, 0, 0, ""},
		{"truncated", 0, 0, 0, clean[:len(clean)-1]},
		{"two documents", 0, 0, 0, clean + clean},
		{"missing status", 0, 0, 0, strings.Replace(clean, `"exit_status":0,`, "", 1)},
		{"mismatched status", 0, 0, 0, strings.Replace(clean, `"exit_status":0`, `"exit_status":1`, 1)},
		{"check interrupted", 0, -1, 0, clean},
		{"report interrupted", 0, 0, -1, clean},
		{"admitted hole", 0, 0, 0, strings.ReplaceAll(clean, "accepted", "accepted:with-holes")},
		{"admitted axiom", 0, 0, 0, strings.ReplaceAll(clean, "accepted", "accepted:with-axioms")},
		{"assumed", 0, 0, 0, strings.Replace(clean, `"assumed":[]`, `"assumed":["a"]`, 1)},
		{"missing assumptions", 0, 0, 0, strings.Replace(clean, "assumed", "missing", 1)},
		{"missing axioms", 0, 0, 0, strings.Replace(clean, "axioms", "missing", 1)},
		{"missing holes", 0, 0, 0, strings.Replace(clean, "with_holes", "missing", 1)},
		{"nonzero axioms", 0, 0, 0, strings.Replace(clean, `"axioms":0`, `"axioms":1`, 1)},
		{"nonzero holes", 0, 0, 0, strings.Replace(clean, `"with_holes":0`, `"with_holes":1`, 1)},
		{"cached", 0, 0, 0, strings.Replace(clean, "elaborated_this_run", "missing", 1)},
		{"unchecked", 0, 0, 0, strings.Replace(clean, "kernel_checked", "missing", 1)},
		{"module mismatch", 0, 0, 0, strings.Replace(clean, "identity", "other", 1)},
		{"panic", 0, 0, 0, strings.Replace(clean, `"caught":[]`, `"caught":[{}]`, 1)},
		{"limit on rejection", 1, 3, 3, limited},
		{"incorrect refusal", 1, 1, 1, strings.Replace(rejected, "TypeMismatch", "Parse", 1)},
		{"missing hole", 2, 1, 1, strings.Replace(hole, "with_holes", "other", 1)},
		{"killed on limit", 3, 3, -1, limited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if compare(examples[tc.row], tc.check, tc.report, []byte(tc.doc)) == nil {
				t.Fatal("accepted inconsistent result")
			}
		})
	}
}
