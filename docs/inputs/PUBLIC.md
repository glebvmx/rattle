# Repeating dependency resolution without private artifacts

This maintainer experiment used public downloads on a Linux x86-64 host, empty tool caches and no repository credentials. The host OS and system tools were already provisioned. The exercise covers input acquisition and resolution. An independent reviewer still needs to repeat it on a separately provisioned host.

## Inputs and controls

1. Check the [inventory and instructions](README.md). In separate disposable directories fetch the upstream commit `3237c1496bb7566637d2bacf51c67d8c984d4e56` from the public fork and both [pinned consumers](../../VERIFICATION.md#compatibility) by full ID. Confirm each checkout with `git rev-parse HEAD`. Set `RATTLE` to the absolute upstream **rattle subdirectory**, and `LZ4` and `ACL` to the consumer roots.
2. Recover the [lock from LZ4](README.md#consumer-locks) and compare its SHA-256 before copying it into the empty lock location at `$ACL/MODULE.bazel.lock`. Neither consumer uses a substitute module declaration. Override only the Rattle path.
3. Start with empty homes and an empty repository cache. Verify the downloaded Bazel 9.3.1 executable and the six dated Rust components against [the pins](artifacts.tsv). Keep downloads outside the source roots. Record the host and versions. Never let a preinstalled tool shadow a reviewed one.
4. Follow the Cargo procedure in the inventory. For Bazel, set `CACHE` to an absolute scratch path. Use a fresh `OUT` directory per invocation. In each module run both `query` and `fetch` online, then repeat disconnected with loopback enabled. Keep the repository cache, replace the home and output directories, disable downloads and preserve lockfiles.

For example, with Bash and the verified Bazel executable on PATH, run this function once per operation and module. Each invocation makes a fresh output root under the system temporary directory. Keep that directory outside the sources. Run the online phase before disconnecting and the offline phase after isolation.

```sh
resolve_module() (
  set -eu
  root=$1
  action=$2
  mode=$3
  OUT=$(mktemp -d)
  case "$action" in query|fetch) ;; *) exit 1 ;; esac
  args=()
  case "$mode" in
    offline) args+=(--repository_disable_download) ;;
    online) ;;
    *) exit 1 ;;
  esac
  if [ "$root" != "$RATTLE" ]; then
    args+=(--override_module=rattle="$RATTLE")
  fi
  cd "$root"
  bazel --batch --nosystem_rc --nohome_rc --output_user_root="$OUT" \
    "$action" --repository_cache="$CACHE/repos" --lockfile_mode=error \
    "${args[@]}" //...
)
# Online example. Repeat with "$LZ4" and "$ACL".
# resolve_module "$RATTLE" query online > rattle.online
# resolve_module "$RATTLE" fetch online
# After disconnection, repeat for each module in a new home.
# resolve_module "$RATTLE" query offline > rattle.offline
# resolve_module "$RATTLE" fetch offline
```

Save query stdout to a file only on successful exit. Compare the complete sorted lists between modes. Use `LC_ALL=C sort targets.txt | sha256sum` with pipefail for the digests below. A query enumerates labels. Fetch analyzes the requested target pattern and obtains repositories. Its count can differ from the query.

## Results

The [public checks](../../BUILD.md#public-checks) also passed offline at fork commit `9f94693fd306aa2833e2ecd011f2f42838fe9e63` in a fresh full public clone with a new cache and the pinned Go 1.27.5 distribution. These checks exercise the fork tooling. They do not require the private compiler.

All six Rust installer hashes and all 21 registry crate hashes matched. Cargo 1.99.0-nightly (`eb98b54bc`) reported 47 packages including workspace members with `metadata --offline --locked` in a fresh Cargo home. A first attempt with quiet output left an empty vendor configuration and failed on mimalloc. Disabling quiet mode and checking the generated file fixed offline resolution without changing the lock.

| Module | Query labels in each mode | SHA-256 of sorted labels |
| --- | ---: | --- |
| Rattle | 20,575 | `a2898e1f13b470c413655c69a85705b893ce3731908f61add9c0523ed6bd59e1` |
| LZ4 | 39 | `1e778eb6cc13d427e3f45357223b87182ba4d225b4d05f30eff2f1752f689f60` |
| ACL | 15 | `885531d6a2ed49ba7682a952c6b356b1a725e00f3c0a186ba8deb72c525418fb` |

With downloads disabled and networking isolated, `fetch` succeeded for 12,147 Rattle, 18 LZ4 and 6 ACL targets. All six online and offline fetches reported zero build actions. The module locks stayed unchanged.

## Debian package retrieval

All [170 package archives](debian-origins.tsv) were downloaded without installing them. The existing Debian archive keyring (package version 2025.1) and `gpgv` verified both InRelease files. The signed dates and the security index expiry were checked at retrieval. For each suite the SHA-256 of `main/binary-amd64/Packages.xz` matched the signed record. Each package matched both the index and [the inventory](debian.tsv) by name, version, architecture and archive SHA-256. The control fields came from `dpkg-deb`.

| Suite | InRelease date (UTC) | InRelease SHA-256 | Packages.xz SHA-256 |
| --- | --- | --- | --- |
| trixie | 2026-11-21 09:15:44 | `bfacad4ca61899ce20d4a0d439f29339f66541561b67506364efb88e27dee870` | `be3d7d96a040eda0505c1808cccc67f183bbc05dff0842c50f88e6c396557412` |
| trixie-security | 2026-12-29 21:53:24 | `7d11d3a4511cc6667cfcaa11ac5ce0972af36c6fff7dd75abcec7dbe16f09208` | `8f480d409eba429e019fd17aaaac1fdf162f82dd2e31a27ac49e45f4874be31d` |

These URLs and signed records describe one acquisition. Mirrors rotate and signed indexes expire. Obtain a trusted keyring independently, verify the applicable signed metadata and use authenticated historical sources for older versions. Stop on any mismatch.

**Still open.** Reconstruct the OS from verified packages. Check remaining publisher signatures and review redistribution rights for each component. Audit the presence of every required input in disconnected execution. A successful fetch cannot establish that every build action can run offline. The private control A binaries, raw logs, proof outputs and caches were outside this exercise. No compiler was built, no theorem was rechecked and no consumer was executed by these commands. See the [evidence boundaries](../../VERIFICATION.md).

## Future cross-machine comparison

Both baseline bootstrap slots have been used. Apply this procedure only to a separately authorized candidate with recorded changes to binary inputs.

1. Reserve its source ID, version and exact input manifest. Review the source, locks, host image, toolchains, bootstrap commands and expected outputs before starting. Allocate two independent Linux x86-64 machines with AVX2. Assign one as the candidate producer and keep the other comparison-only.
2. Use clean roots without prior compiler, proof or action caches. Record OS, CPU, kernel, native tools, file hashes, paths, locale, time zone, umask, environment, timestamps, memory limits, job counts and network isolation. Keep absolute workspace paths and controlled inputs equal. List every remaining difference.
3. Run the approved bootstrap once per machine offline. Keep logs, exit codes and stage manifests even for a failed run. Require recursive equality of optimized stages 4 and 5 within each run. Never repair results by rerunning a stage or replacing outputs.
4. Compare the Rattle and AnTT executables by hash and byte comparison across machines. For mismatches retain both originals and report differing ELF sections, build IDs, paths and relevant host differences. A normalized comparison can support diagnosis only. Leave any unexplained divergence open.
5. Review the report independently. Require [fresh verification](../../VERIFICATION.md#required-checks) of changed inputs before adoption. Only the designated candidate may advance. Preserve the earlier baseline and its recovery pins.
