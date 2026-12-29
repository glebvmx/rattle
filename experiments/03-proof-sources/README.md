# RND-03 — Bind a copied theorem to its source tree

Outside Bazel, [the baseline CLI](../../rattle/compiler/cli/rattle/src/inputs.rt)
checks files at the paths recorded when the proof was produced. An absolute
path can still refer to the original tree after a copy. The Go preflight
compares the **copy** with a trusted inventory before the usual verdict.

## Use with control A

On an isolated Linux stand, prepare a trusted input directory from an
already checked run. Include exactly one nonempty `.theorem`, its complete
Rattle sources, specifications, proofs, sidecars and other local inputs.
Use a clean directory path. Keep the inventory and all future outputs
outside the directory. From the fork root, capture the original once.

```sh
set -eu
tool=experiments/03-proof-sources/main.go
go run "$tool" snapshot "$original" > "$records/original.sha256"
sha256sum "$records/original.sha256"
```

Retain that digest independently with the verified run's source revision,
compiler digest and arguments. Set `pin` to the reviewed 64 lowercase hex
digits. Never derive it from the directory being checked.

```sh
set -eu
go run experiments/03-proof-sources/main.go check "$copy" "$pin"
```

Stop on nonzero exit. A zero exit permits proceeding to the original
`rattle verdict` with the checked theorem in this copy and the reviewed
inputs. Keep the compiler, logic, cache and final verdict checks in force.
The preflight alone establishes file equality. It never produces a proof.

The manifest includes every regular file, even those with unconventional
extensions. Each line contains SHA-256, two spaces, the relative path and
a newline, in Go directory walk order. A new file changes the digest, even
if an unmodified source tree still exists at the old location. Symlinks,
special files and names requiring backslash or newline escaping are refused.
File modes, timestamps and empty directories are outside the comparison.

## Checks and trust boundary

Run `go test -count=1 experiments/03-proof-sources/*.go` in CI. The tests
use opaque data for the theorem, an unchanged copy, edits, removals, extra
module candidates, ambiguous inputs and an incorrect pin. For a stand check
repeat with a retained theorem and its reviewed sources. Confirm that a
copy passes, then that changing a file in a disposable copy fails while
the original stays unchanged.

This experiment trusts the original pairing, the operator's inventory
scope, the pin, the Go toolchain and an isolated filesystem with stable
ancestors and no concurrent writer through the verdict. It cannot infer
which dependencies the compiler read, validate an arbitrary theorem or
protect inputs outside the directory. A proof copied without its sources
is refused. No compiler, cache format, kernel or axiom policy changes.

## Isolated copy check

The retained compiler A produced a 1,602,798-byte theorem for the slice
generator experiment. An offline check accepted a copy of that theorem,
its caller, local proofs, BUILD file and candidate patch. A trailing
newline in the source, a missing proof and an extra file each caused
a refusal. Restoring the files restored acceptance. This tests the
selected inventory only. The dependency closure and final verdict are
outside this comparison.

## Origin and decision

AlxcBTW's work in [rattle-foundation/rattle #83](https://github.com/rattle-foundation/rattle/pull/83)
([first change](https://github.com/rattle-foundation/rattle/commit/b1b42db34c1da4d0de50978e32457ce6356448cd),
[relative paths](https://github.com/rattle-foundation/rattle/commit/77df36956434624b54012ab371ca6b4430ae808d),
[recorded folder](https://github.com/rattle-foundation/rattle/commit/0bfe88f944f483eb364c775d2d1c7698a25c44af))
was adapted by raxosiris in [rattlelang/rattle #169](https://github.com/rattlelang/rattle/pull/169)
at [13755a03](https://github.com/rattlelang/rattle/commit/13755a03b6a1e44e51ff1f29d87f1c43ae9efc10).
Both projects use Apache-2.0. This independent Go implementation uses
the fork's [Apache-2.0 license](../../LICENSE). No donor code was imported.

Keep this check experimental. The donor's compiler change extends
`StoredInputs` with the original directory. A native port requires a
new compiler candidate, a compatibility decision for existing artifacts
and separate verification. Control A stays frozen.
