# Verification evidence

The [upstream threat model](rattle/docs/THREAT_MODEL.md) and [AnTT trusted base](antt/README.md#trusted-base) define the starting assumptions. Proofs concern MIR and formal machine models. The source-to-MIR translation, contract interpretation, toolchain, driver, caches, linked AnTT and musl, foreign contracts and correspondence to actual Linux and x86 hardware remain relevant trust assumptions.

## Required checks

Run tests on a trusted snapshot in isolation. Keep the executable identity and logs for each command. From the Rattle subdirectory, upstream specifies the following separate test runs.

```sh
bazel test --define checked=off //...
bazel test //compiler:proved //compiler:verdicts
```

The first invocation alone cannot establish compiler proof coverage. Record both results and perform the [independent backend recheck](rattle/bootstrap/recheck/README.md) with KERNEL=both in clean, isolated environments. Preserve the original claim, verdict, kernel configuration, axiom reports and any unverified steps. Confirm overflow checking and review all changes to admitted assumptions or trust boundaries.

For negative tests, pair a known valid example with a false statement, broken postcondition or invalid proof term. Check that the positive case succeeds and the negative case is rejected for the expected reason. A timeout, missing dependency, crash or skipped check is inconclusive and blocks acceptance.

## Compatibility

- [LZ4 input](https://github.com/glebvmx/rattle-rnd/tree/d42e896630e33e1801a043cf2a2ee8f8ef0e593e) covers strict and permissive decoding, caller-owned output windows, edge conditions, differential checks and existing proofs.
- [ACL input](https://github.com/glebvmx/rattle-acl-engine/tree/c68d82d55426a178ed811b88ac725fb0710b5180) covers classification, preservation, counterexamples, equivalence and the expected UNKNOWN response on exhausted budgets.

Keep consumer checkouts disposable. Record each check with its source commit, compiler hash, test environment, logs and result. Compare the installed file and the Bazel output of the original [bootstrapped rule](rattle/BUILD.bazel) with the [released executable digest](RECOVERY.md).

## Initial measurements

The [first hosted run](https://github.com/glebvmx/rattle/actions/runs/52383975754) used revision `af889322e5b76e7bd7b7b318ce04e82b06a6377c` and the existing amd64 package. All four jobs passed. Times include checkout and dependency resolution on separate Ubuntu 24.04 runners. They are individual observations, unsuitable for measuring small compiler speed changes.

| Check | Elapsed | Coverage |
|---|---:|---|
| [Integrity](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031373634) | 21 s | Source identity and input hashes |
| [Upstream](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031591103) | 11 min 12 s | cat program family |
| [LZ4](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031591164) | 10 min 17 s | Strict and permissive decoding, proof hashes, migration and regression |
| [ACL](https://github.com/glebvmx/rattle/actions/runs/52383975754/job/162031591181) | 20 min 20 s | Default verifier with positive and negative proof cases |

The [recovery record](https://github.com/glebvmx/rattle/pull/1#issuecomment-8164433080) covers the published assets and independent compiler selection checks. The first hosted run verified the packaged and installed files. A separate offline check verified both consumers' Bazel outputs with SHA-256 and cmp. Subsequent topic runs check all three Bazel outputs directly.

In a disconnected Debian 13 user space, the upstream stack runner passed in 161.45 s including 72 Bazel actions and checks of core and std. An existing AnTT executable checked 2,178 declarations in 85 standard library modules with its cache disabled. Its locally measured SHA-256 was `b5675ff69747af4849c0019902cff3796a9473df0e23e723cbe721ff355d7aae`. Its provenance was not independently attested.

The native CLI sample used the upstream fixture gate's nat, char and string extensions. There were 49 successful cases, 40 expected diagnostic rejections, two undetermined implicit cases and two expected resource limits. The last two categories are separate from proof rejections. Full upstream coverage, independent VM reproducibility and the dual-kernel backend recheck remain open.

## CI scope

The [stand procedure](ci/stand/README.md) covers the fork's pinned compiler. GitHub Actions checks its manifest and Go driver on every baseline run. The heavy tests run separately on an isolated stand. Check the compiler digest and the logs of each suite before attributing any result to the fork compiler.

The [workflow](.github/workflows/baseline.yml) checks ancestry and rejects edits to the original implementation, proofs, bootstrap, skills and license files. Topic pushes also run three isolated suites using [pinned inputs](ci/baseline.go). Each restores the original source bundle and verifies both the package and the executable. Pull requests and protected branch pushes repeat the source check. Consult the topic run for regression results.

- Upstream runs the cat family with std, baseline and optimized variants.
- LZ4 uses the consumer's input checks, liblz4 comparison, proof digests, migration proofs and decode test.
- ACL exercises the consumer's standard verifier including theorem artifacts, verdict comparison, empty axiom reports, two false contracts, a borrow violation and false AnTT statements for IPv6 and IPv4. The privileged network namespace suite is outside this job.

Treat inconclusive reports, skipped required tests, new axioms and disabled proof checks as blockers. Never use a weakened proof configuration to obtain a passing result. The hosted image and network dependencies can change. These jobs do not establish offline reproducibility, full upstream coverage or a dual-kernel backend recheck.

For performance comparisons, record the input hash, CPU model, concurrency, elapsed time and peak memory. Separate cold dependency resolution, compiler execution, proof checks and warm-cache results. Use the same fixture and compiler digest across runs.
