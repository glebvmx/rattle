# Retained compiler regressions

Run on Linux amd64 in a disposable offline VM with an unprivileged user.
Use a reviewed full fork checkout. Mount each retained compiler root and its
own core artifacts read-only. The [A record](../../ci/stand/README.md) and
[RC2 report](../candidate/RC2.md) identify the compilers. Neither executable
is in the public repository.

Set four absolute directories. `CONTROL_A` and `CONTROL_RC2` each contain
`rattle/build/rattle`. `CORE_DIR` (A) and `CORE_RC2` each contain `core.rti`
and `core.rtm`. Run from the checkout root.

```sh
cd experiments
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off
go test -count=1 -v -tags=stand ./11-compiler-fix ./18-regression
```

The stand test checks all six SHA-256 pins before invoking either compiler.
Missing inputs fail the test. Never substitute a new build. The public Go
suite exercises the rejection checks without any compiler.

Both tools must accept the corrected bounds and reject the two malformed
inputs at their original positions. The [proposed wording](../11-compiler-fix/)
is still an interpreter experiment. Both reject unordered alternatives.
Only RC2 accepts the [second guard binding](../17-guard-lets/) and returns
zero when interpreted. It must still reject the fixture at limit one.

These are selected compiler cases. Retain the [full verification requirements](../../VERIFICATION.md)
for every new candidate.
