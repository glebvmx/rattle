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

Prove that both consumers used the intended compiler. Keep their own repositories untouched. Report each check separately with source commit, compiler hash, test environment, logs and result. The evidence available so far covers Git recovery and package integrity. Proof checking and consumer regressions are pending.

## CI scope

The [workflow](.github/workflows/baseline.yml) checks ancestry and rejects edits to the original implementation, proofs, bootstrap, skills and license files. Topic pushes also run three isolated suites using [pinned inputs](ci/baseline.go). Each restores the original source bundle and verifies both the package and the executable. Pull requests and protected branch pushes repeat the source check. Consult the topic run for regression results.

- Upstream runs the cat family with std, baseline and optimized variants.
- LZ4 uses the consumer's input checks, liblz4 comparison, proof digests, migration proofs and decode test.
- ACL exercises the consumer's standard verifier including theorem artifacts, verdict comparison, empty axiom reports, two false contracts, a borrow violation and false AnTT statements for IPv6 and IPv4. The privileged network namespace suite is outside this job.

Treat inconclusive reports, skipped required tests, new axioms and disabled proof checks as blockers. Never use a weakened proof configuration to obtain a passing result. The hosted image and network dependencies can change. These jobs do not establish offline reproducibility, full upstream coverage or a dual-kernel backend recheck.

For performance comparisons, record the input hash, CPU model, concurrency, elapsed time and peak memory. Separate cold dependency resolution, compiler execution, proof checks and warm-cache results. Use the same fixture and compiler digest across runs.
