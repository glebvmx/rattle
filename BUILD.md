# Building from the captured source

Use an isolated x86-64 Linux environment with AVX2. For a source bootstrap and full proof recheck, plan for at least 48 GiB RAM and 150 GiB free disk. These are planning figures. Record actual resource use on the test host.

## Select the path

For a known toolchain, restore the [original amd64 package](RECOVERY.md). Verify its hashes before use. Keep it separate from any experimental build. Do not rebuild or republish the released package.

The two scheduled reproducibility experiments start from clean copies of the upstream snapshot. They do not take a prebuilt compiler as a bootstrap argument. The following commands describe the upstream source path inside each authorized run. They are not part of routine CI.

## Prepare inputs

- Resolve Rust from [rust-toolchain.toml](antt/rust-toolchain.toml), including nightly-2026-08-15 and the x86_64-unknown-linux-musl target. Retain Cargo.lock and the local allocator replacement in the bootstrap tree.
- Use Bazel 9.3.1. Preserve the [module manifest](rattle/MODULE.bazel), lockfile, repositories, registries and toolchains. Include GCC, a linker, GNU coreutils 8.31 or newer, Bash 4.4 or newer and the OS package inventory.
- Record the checksum and license of every external input. Include model and consumer dependencies when running those suites. Keep input archives separate from compilation results and proof caches.

## Bootstrap

Start in the monorepo root with all inputs present. Record the run ID and environment before the first command.

```sh
cd rattle
./bootstrap.sh
sha256sum build/stage4/rattle build/stage5/rattle build/rattle
```

The script builds AnTT, generates sources and creates the first compiler using the reference frontend. It then builds the full compiler and an optimized intermediate compiler. It compares the final two O3 directories recursively. Preserve the exit status and the full comparison result.

For the second experiment, disconnect the environment from the network before starting, use only verified inputs and start with empty result caches. Both starts count toward the limit of two, including interrupted runs. Never automatically retry. Compare the two output hashes and the original executable separately. Investigate differences in build IDs, embedded paths, flags, native tools and linked components without changing the original files.

The dependency archive and cross-environment bootstrap have not yet been verified.

## Audited inputs

[Eight input checksums](ci/build-inputs.sha256) pin the bootstrap entry point, Rust toolchain descriptor, Cargo lock, Bazel version, module, lock and the x86 model's Lean descriptors. The Git tree additionally pins all scripts and local replacements. Cargo.lock records 21 registry packages. The bootstrap copies the lock, patches mimalloc to the local implementation and compares registry sources and checksums against the original. Preserve both the archives and registry metadata for cold Cargo resolution.

Bazel directly requests rules_cc 0.2.18, rules_rust 0.74.0, bazel_skylib 1.9.0, platforms 1.1.0 and rules_shell 0.8.0. Verify the [Linux x86-64 binary](https://releases.bazel.build/9.3.1/release/bazel-9.3.1-linux-x86_64.sha256) against SHA-256 `7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c`. Bazel and Cargo resolve different dependencies. An archive of crates alone cannot provision the full test environment.

A historical bootstrap log recorded equal final stages and the executable SHA-256 from [Recovery](RECOVERY.md). The stage directories are no longer available for a fresh comparison. Two later starts in that log end at stage 1 without a result. These observations do not establish clean-room reproducibility.
