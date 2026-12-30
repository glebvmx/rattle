# Rattler candidate source

This opt-in profile stages the following changes in a separate checkout. It leaves the fork's frozen source and original build path intact. No candidate executable is distributed.

1. [RND-01](../01-recheck/) checks both listing producers before comparing their output.
2. [RND-02](../02-caches/graph/) requires a pinned plan from the configured verdict action.
3. [RND-07](../07-from-mut/) connects a one-element loan to its final owner.
4. [RND-08](../08-as-mut-slice/) states implementation-specific mutable slice relations.
5. [RND-09](../09-fill-with/) relates generator calls to the ordered slice result.

Use a trusted full checkout and a new directory on the isolated stand. Review the patch and the [expected Git tree](main.go) together. From the fork root, run

```sh
set -eu
dst=$(mktemp -d)/candidate
git clone --no-local --no-checkout . "$dst"
git -C "$dst" checkout --detach 3237c1496bb7566637d2bacf51c67d8c984d4e56
cd experiments
GOPROXY=off GOTOOLCHAIN=local go run ./candidate "$dst"
git -C "$dst" diff --cached --stat
```

The command requires a fresh checkout at the original revision. It applies each patch to the working tree and index and verifies the complete tracked tree after each step. It prints only the final tree on success. On error the disposable directory may be partially staged. Discard it. Never resume from a partial tree.

## Soundness

The source selection TCB includes the reviewed profile, Git, Go and the host. Use a normal full checkout with trusted Git configuration, no sparse paths and no concurrent writers. A matching tree identifies the staged sources only. It cannot authenticate a compiler, a cache or a proof. The [full verification requirements](../../VERIFICATION.md#required-checks) still apply. A baseline status covers control A only.

## Copied program verification

For the supported tracked program and core logic, require the
[RND-03 sealed verdict](../03-proof-sources/) with independently
recorded snapshot and compiler digests. Do not accept a successful
inventory check alone. Keep the original layout for older artifacts.
This external check makes no change to the compiler or proof format.
