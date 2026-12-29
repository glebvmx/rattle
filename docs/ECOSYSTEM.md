# Ecosystem survey, 28 December 2026

This is a static comparison with the [original snapshot](../UPSTREAM.md). Git tree IDs, documentation and GitHub Actions runs provide evidence about structure and automation. No external patch has been imported or executed. Different IDs can reflect documentation alone. Matching kernels do not guarantee identical elaboration, trust assumptions or proof acceptance.

All five language repositories differ in the AnTT crates, compiler, bootstrap, logic and library trees, allowing for renamed paths in Rattlex. Test the pinned LZ4 and ACL sources before assuming source or ABI compatibility. CI counts below refer to the sampled commit.

| Project | Architecture and maintenance evidence | Trust and compatibility questions |
|---|---|---|
| [Open Rattle](https://github.com/openrattleorg/rattle/tree/2140cf993f1634d09f9cf400884f8d63a1e37439) | Adds a stack and a broad automation matrix. 88 runs include a [failure](https://github.com/openrattleorg/rattle/actions/runs/52362558565) and a [success](https://github.com/openrattleorg/rattle/actions/runs/52362299999). | Kernel and x86 trees differ. Map failures to actual proof jobs and isolate changes in the model and checker. Broad CI increases upkeep. |
| [rattlelang](https://github.com/rattlelang/rattle/tree/b7080eded1908c597dde0c3864d895fbcc1511f5) | Language and verification reporting focus. One [green workflow](https://github.com/rattlelang/rattle/actions/runs/52288506565). | Same kernel tree, changed x86 model. Check interrupted and incomplete results against the original API. Reporting tests look separable. |
| [Guizo](https://github.com/guizo-lang/guizo/tree/5e5ca37feffa5ce532a154e9d6cbeb49d337dd8c) | Retains the original layout and adds guizo. Three successful runs including [guizo-checks](https://github.com/guizo-lang/guizo/actions/runs/52357803426). On 29 December 2026 the GitHub API confirmed the result, but the public run page returned HTTP 404. | Kernel and x86 trees differ. Map proof targets, CLI and module names before extracting portable tests. |
| [Rattlex](https://github.com/chigwell/rattlex/tree/db029b78b3cfa5ab2d464a632f4116f709233bdf) | Renamed paths and Docker packaging. [Release collection passed](https://github.com/chigwell/rattlex/actions/runs/52265194421). | Kernel and x86 trees match. The simplified Docker build uses `--unproved`. Evaluate packaging in isolation and require original proof checks. |
| [papaonlegs/rattle](https://github.com/papaonlegs/rattle/tree/64f8b7b7ac9300b3c28d648a76f287503d69e31f) | Similar structure to Open Rattle, including slow-kernel and trusted-base work. No Actions runs found for the sampled SHA. | Both trees differ. Compare with Open Rattle to isolate unique changes. Maintenance and proof coverage remain uncertain. |
| [rattle-registry](https://github.com/papaonlegs/rattle-registry/tree/09a608b484460ae8ecac1c8de3acf8c121e62eb7) | Static Bazel registry. [Validation passed](https://github.com/papaonlegs/rattle-registry/actions/runs/52259623989). | No compiler or kernel. Resolution order and archive availability affect the supply chain. Retain module bytes separately. |

## Package discovery

Use [Rattle on Legs](https://rattle.onle.gs/m/rattle_lz4_block/) as a first place to look for community packages. Confirm the module name, maintainer, version and checksum against the publisher's release before using any source archive. This recommendation leaves the baseline's registry configuration, dependency pins and proof requirements unchanged.

On 29 December 2026, the [catalogue entry](https://github.com/papaonlegs/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/modules/rattle_lz4_block/metadata.json) listed `rattle_lz4_block` 0.1.2 and 0.1.3. The [0.1.3 source record](https://github.com/papaonlegs/rattle-registry/blob/987fd1acf5a665304ed5096c8030ea111ecd7106/modules/rattle_lz4_block/0.1.3/source.json) points to the publisher's GitHub release. The downloaded archive matched the registry digest and its module declaration matched the registry copy. The publisher had also released [0.1.6](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.6), which was absent from that catalogue snapshot. See the [compatibility record](../VERIFICATION.md#compatibility) for the revision used in verification.

Before adopting a Rattler registry, test the same pinned module in an isolated consumer with an empty cache. Compare its source bytes, lockfile, proof results and offline behavior with the original source. Document how to restore the index and permitted source archives independently.

## Selective backlog

See the [adoption plan](ADOPTION.md) for the experiment results and the proposed static registry.

1. Test verification status reporting on true, false and interrupted claims. Compare exit codes and reported outcomes. Inventory assumptions in slow-kernel and trusted-base jobs against both kernels and the original threat model.
2. Evaluate a local registry with identical lockfile and input hashes on a disconnected, empty cache. Evaluate portable Guizo checks and Rattlex packaging separately, requiring the same ABI, proofs and consumer results.
3. Review compiler, kernel and model changes individually. Require a licensed, pinned patch, a statement-level comparison, rejection tests and both consumers before any port. A single sample cannot establish long-term maintenance or soundness.
