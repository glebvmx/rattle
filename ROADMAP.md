# Roadmap

## Preserve the research release

The first milestone covers provenance, attribution, independent backup, restoration, protected refs and release integrity. Compiler behavior stays unchanged. The original Git tree and the existing compiler package have been restored and checked locally.

## Establish evidence

Complete the dependency archive. Compare two isolated source bootstraps, including a cold offline run. Run the standard tests and independent proof checks, record negative cases, and check existing LZ4 and ACL consumers. Publish reproducible measurements alongside the trusted computing base and open limitations.

## Evaluate future changes

Compare the compiler, AnTT, assurance boundaries and CI of related projects. Review candidate improvements one at a time with pinned origins, licenses, compatibility tests and independent review. No third-party change enters the preserved snapshot.

See the [ecosystem comparison and backlog](docs/ECOSYSTEM.md). Keep a separate pull request per candidate. Each proposal needs provenance, compatibility evidence, a description of changed trust assumptions and independent review.

## Development process

Keep `main` stable. Integrate topic branches through `develop` and promote reviewed snapshots to `main`. The baseline source paths are frozen for this milestone. Require CI on the exact head and resolve review threads before merging. The maintainer records the independent review result against that revision. A status entered by the maintainer is not a separate GitHub approval. Withhold it on failed or incomplete required regressions.
