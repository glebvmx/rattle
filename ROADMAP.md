# Roadmap

## Preserve the research release

The first milestone covers provenance, attribution, independent backup, restoration, protected refs and release integrity. Compiler behavior stays unchanged. The original Git tree and the existing compiler package have been restored and checked locally.

## Establish evidence

The two authorized [offline controls](ci/stand/README.md#offline-controls) are complete. Preserve the dependency archive, control A and the [verification records](VERIFICATION.md#ci-scope) for upstream, LZ4 and ACL. Keep B for comparison. Cross-machine reproducibility and broader independent proof coverage remain open. No further bootstrap is authorized for this baseline.

## Evaluate future changes

Compare the compiler, AnTT, assurance boundaries and CI of related projects. Review candidate improvements one at a time with pinned origins, licenses, compatibility tests and independent review. No third-party change enters the preserved snapshot.

See the [ecosystem comparison and backlog](docs/ECOSYSTEM.md). Keep a separate pull request per candidate. Each proposal needs provenance, compatibility evidence, a description of changed trust assumptions and independent review.

## Development process

Keep `main` stable. Integrate topic branches through `develop` and promote reviewed snapshots to `main`. The baseline source paths are frozen for this milestone. Require CI on the exact head and resolve review threads before merging. The maintainer records the independent review result against that revision. A status entered by the maintainer is not a separate GitHub approval. Withhold it on failed or incomplete required regressions.

## Backlog

The following items are proposals. They do not authorize another bootstrap of the preserved version, changes to protected paths or the publication of binaries. The [project plan](docs/ctx/project.yaml) records the same work.

### Cross-machine reproducible bootstrap

**RATTLER-01.** For a future authorized candidate with changed build inputs, compare isolated cold builds on two independently provisioned Linux x86-64 machines. Preserve the identity of the toolchain, source, dependencies and environment on each host. Record paths, timestamps and parallelism. Compare stages 4 and 5 within each build and compare the final Rattle and AnTT bytes across hosts. Publish the comparison method and any unexplained differences. Keep the existing A/B record as a same-host measurement.

### Public independent verification

**RATTLER-02.** Inventory the full dependency closure and redistribution terms. Publish a versioned manifest of primary sources and checksums, a cache preparation recipe, and instructions for obtaining inputs that cannot be redistributed. Include the consumer lockfiles and explain how to verify the pins independently.

Have an external reviewer start from a clean public checkout with no project credentials. Record which source, offline, dual-kernel, negative and consumer checks can be repeated, which inputs remain unavailable and how results differ. Publish a sanitized record. Keep maintainer attestations and private executables out of this path. See [current limits](BUILD.md#building-outside-the-project).

### First compiler fix

**RATTLER-03.** Select a confirmed compiler defect. Start with the smallest Rattle program that demonstrates it. Record the expected and observed behavior, exact command, pinned revision and exit status. Submit a narrow candidate patch outside the frozen paths with a failing-before, passing-after regression and a nearby negative case. Compare proof obligations, diagnostics, CLI and ABI compatibility and both pinned consumers. Require independent review and a separately approved development path before adopting the fix.

### Automated documentation checks

**RATTLER-04.** Add a Go check in CI for local links, heading fragments, images, the workflow badge and renamed repository paths. Check the original README against its pinned Git blob. Include fixtures that catch a broken fragment, a missing asset and a stale link while preserving historical examples and explicit refusal tests. Check external links separately and distinguish rate limits from missing resources. Keep the current required checks intact.

See [Contributing](CONTRIBUTING.md) for how to propose and verify one item.
