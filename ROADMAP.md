# Roadmap

## Preserve the research release

The first milestone covers provenance, attribution, independent backup, restoration, protected refs and release integrity. Compiler behavior stays unchanged. The original Git tree and the existing compiler package have been restored and checked locally.

## Establish evidence

The two authorized [offline controls](ci/stand/README.md#offline-controls) are complete. Preserve the dependency archive, control A and the [verification records](VERIFICATION.md#ci-scope) for upstream, LZ4 and ACL. Keep B for comparison. Cross-machine reproducibility and broader independent proof coverage remain open. No further bootstrap is authorized for this baseline.

## Evaluate future changes

Compare the compiler, AnTT, assurance boundaries and CI of related projects. Review candidate improvements one at a time with pinned origins, licenses, compatibility tests and independent review. No third-party change enters the preserved snapshot.

See the [ecosystem comparison and backlog](docs/ECOSYSTEM.md). See the [adoption order, registry proposal and proof coverage](docs/ADOPTION.md). Keep a separate pull request per candidate. Each proposal needs provenance, compatibility evidence, a description of changed trust assumptions and independent review.

## Development process

Keep `main` stable. Integrate topic branches through `develop` and promote reviewed snapshots to `main`. The baseline source paths are frozen for this milestone. Require CI on the exact head and resolve review threads before merging. The maintainer records the independent review result against that revision. A status entered by the maintainer is not a separate GitHub approval. Withhold it on failed or incomplete required regressions.

## Backlog

The following items are proposals. They do not authorize another bootstrap of the preserved version, changes to protected paths or the publication of binaries. The [project plan](docs/ctx/project.yaml) also records RATTLER-01 through RATTLER-04.

### Cross-machine reproducible bootstrap

**RATTLER-01.** For a future authorized candidate with changed build inputs, compare isolated cold builds on two independently provisioned Linux x86-64 machines. Preserve the identity of the toolchain, source, dependencies and environment on each host. Record paths, timestamps and parallelism. Compare stages 4 and 5 within each build and compare the final Rattle and AnTT bytes across hosts. Publish the comparison method and any unexplained differences. Keep the existing A/B record as a same-host measurement. Follow the [comparison procedure](docs/inputs/PUBLIC.md#future-cross-machine-comparison).

### Public independent verification

**RATTLER-02.** The [inventory](docs/inputs/) and [public resolution record](docs/inputs/PUBLIC.md) identify source pins, the consumer lock, licensing evidence and the cache preparation steps. Complete the review of redistribution conditions and reconstruct the OS from signed indexes.

Have an external reviewer start from a clean public checkout with no project credentials. Record which source, offline, dual-kernel, negative and consumer checks can be repeated, which inputs remain unavailable and how results differ. Publish a sanitized record. Keep maintainer attestations and private executables out of this path. See [current limits](BUILD.md#building-outside-the-project).

### First compiler fix

**RATTLER-03.** The [missing plus diagnostic](experiments/11-compiler-fix/) has a minimal reproducer, a one-line candidate outside the frozen paths and an isolated failing-before, passing-after test. The running compiler still has the original diagnostic. Compare proof obligations, diagnostics, CLI and ABI compatibility and both pinned consumers. Require independent review and a separately approved development path before adopting the fix.

### Automated documentation checks

**RATTLER-04.** The [offline checker](ci/docs/README.md) runs in Baseline inputs. It checks relative links, fragments, images, the badge, the original README blob and the former fork path. Run the external audit separately on reviewed URLs and investigate missing or inconclusive responses. Continue visual review for layout and unsupported Markdown.

### Licensing and a source release

**RATTLER-05.** Before proposing a first Rattler release, review the exact files a user would receive.

- Map each component to its origin, license, applicable notices and modifications. Include ported patches, third-party code, test data, artwork and the bootstrap inputs. Review [Apache-2.0](LICENSE), [NOTICE](NOTICE) and nested terms separately. Record what may be redistributed and flag any unresolved permissions.
- Compare a source tag with a self-contained source archive. Explain how to obtain the selected compiler sources from the frozen tree and patches. Specify the version, checksums, provenance, dependencies and verification records. Exclude compiler binaries and private infrastructure. Document what an external user can reproduce from the proposed contents alone.
- Keep the GitHub fork relationship through the first stable release. Revisit the decision only as a separate proposal after that milestone. Before any migration, review “Detaching a fork” in GitHub Docs and establish how to retain commit IDs, review history, protected refs, CI, Pages and the preservation release. Keep the original attribution in either case.

See the [source packaging and recovery procedure](release/README.md). Close this item with a reviewed distribution manifest, a proposed release procedure, a recovery test and a list of unresolved blockers. Publication and repository migration require separate decisions.

See [Contributing](CONTRIBUTING.md) for how to propose and verify one item.
