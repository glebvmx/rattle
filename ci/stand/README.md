# Fork compiler CI

The source of record for fork compiler work is [glebvmx/rattle](https://github.com/glebvmx/rattle). The first baseline uses the unchanged [source](https://github.com/glebvmx/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56) and the executables identified by [compiler.sha256](compiler.sha256). Recover the control A bytes by digest from the private archive. Stop if an input is missing or mismatched. No job may bootstrap a replacement.

## Offline controls

Two sequential cold runs of the upstream bootstrap on Linux amd64 with AVX2 used separate filesystems and network namespaces on one machine. Both used Rust nightly-2026-08-15, vendored dependencies, the same source path and 11 bootstrap jobs. The private input archive SHA-256 is `cd6af40ba8763724de548f7827ae896cb4ffd9d06abe7352412994da299ca46a`.

| Control | Elapsed | Max RSS in KiB per process | Final bytes |
|---|---:|---:|---:|
| A | 2 h 31 min 49.54 s | 7,648,272 | 111,865,824 |
| B | 2 h 35 min 7.53 s | 7,647,268 | 111,865,824 |

The AnTT and first-stage executables matched across runs. Recursive comparisons of stages 2 through 5 matched across runs (630, 837, 837 and 837 files respectively). Each run also matched stages 4 and 5. The final files matched byte for byte. This demonstrates repeatability on this host. The historical package has a different digest. Cross-machine reproducibility, release equivalence and compiler correctness remain open. Keep B as comparison evidence only.

## Two execution boundaries

* GitHub Actions checks ancestry, frozen sources, build inputs, the manifest format and driver tests on hosted runners. Topic pushes run three compatibility suites using the [historical package](../../RECOVERY.md), including the consumer that pins its exact digest. See [verification](../../VERIFICATION.md).
* A trusted operator runs the heavy suites offline. The stand has no GitHub credentials and accepts no workflow jobs or pull request payloads. Run only an independently reviewed driver with the fixed source snapshot. A hosted check alone cannot attest a stand result.

## Stand procedure

Use an unprivileged account on a disposable Linux machine with user and network namespaces, Bash, GNU coreutils, util-linux, iproute2 and Go. From the reviewed fork checkout, prepare a new work directory outside Git. Keep the driver outside both roots.

```sh
work=$(mktemp -d)
GOPROXY=off GOTOOLCHAIN=local go test -count=1 ci/stand/*.go
GOPROXY=off GOTOOLCHAIN=local go build -o "$work/stand" ci/stand/main.go
```

Provision two separate trusted Debian amd64 roots at `$work/qa/sysroot` and `$work/replay/sysroot` with the [archived build tools](../../BUILD.md). Use regular directories under the workspace with no nested mounts or hard links across roots. Give the driver exclusive access for the entire run. In each root put a clean Git checkout of the source above in `/work/tree` and the pinned executable in `/work/tree/rattle/build/rattle`. Provide an empty home, writable tmp, proc and mount points for the four devices listed in the driver. Exclude user rc files, prior proof results and shared writable caches.

* QA needs Bazel 9.3.1 at `/usr/bin/bazel`, a private copy of the archived repository cache in `/opt/bazel-cache` and no prior `/work/bazel`.
* Replay needs the retained control A bootstrap workspace with its generated crates, pinned AnTT, Cargo inputs, vendored configuration and Rust under `/opt/rust`. Use an isolated copy. The compact executable archive alone cannot supply the generated crates. Keep QA outputs separate. Only the final recheck mounts the QA output root read-only.

```sh
cd "$work"
./stand inspect
./stand verify
```

Inspection hashes the two compiler copies, AnTT and Bazel. Verification reserves the results directory once. It runs the [upstream commands](../../rattle/README.md) for all ordinary tests, the manual proof and verdict targets, and the verified CLI. It then runs the [independent backend procedure](../../rattle/bootstrap/recheck/README.md) with listing, MIR and both kernels. The listing, AnTT core and proof artifacts are test tools and outputs. The driver never rebuilds the fork compiler. Isolation assumes trusted inputs and a trusted host. A writable chroot does not defend against a hostile compiler.

Record the exact reviewed Git head, source, manifest and driver hashes, timestamps, exit status, test counts and log hashes. Inspect every start, log and finish file under `results/` and the final summary. Resolve missing, skipped, timed-out or failed required tests, unexplained axioms and compiler mismatches before accepting a run. An incomplete run must stay open. Check the existing logs before considering another test. Never restart a bootstrap.

The first control A run used a one-shot supervisor before this reusable driver was extracted. Reuse evidence only for identical verified inputs and commands. Distinguish that run from a run of this driver. The maintainer records the outcome against the reviewed head after independent review. Never publish private logs, paths or credentials. A backend result applies only to its specific claim and trusted assumptions.
