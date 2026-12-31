# Checking dependency notices offline

On 31 December 2026 the second [maintainer host](PUBLIC.md#second-host-recovery) fetched 43 files directly from the public origins in [artifacts.tsv](artifacts.tsv) using a new directory. All archive and patch hashes matched. The [member inventory](archive-notices.tsv) records paths and SHA-256 values of selected files inside the archives. Use the first three fields to find the corresponding archive pin. The member hash covers the uncompressed file bytes.

| Inputs | Matching members | Other checks |
| --- | ---: | --- |
| 21 crates in [Cargo.lock](../../antt/Cargo.lock) | 43 | All 21 names, versions and archive hashes matched the lock. |
| tinyjson 2.5.1 | 1 | This is the additional Bazel crate. All 22 crates' packaged Cargo.toml names, versions and license strings matched the artifact table. |
| 14 Bazel module archives | 26 | The 13 available [root license digests](bazel-notices.tsv) matched. Six AUTHORS files and seven nested files supplement those roots. |
| 7 registry patches | Outside the tar scan | All seven diffs name only MODULE.bazel in their file headers. Their origin, hashes and review flags remain in the artifact table. |

The 70 paths have 28 distinct content hashes. Retain repeated paths when reviewing attribution. For example, `libmimalloc-sys` includes separate license files under both `c_src/mimalloc/v2` and `c_src/mimalloc/v3`. The nested module files occur in `package_metadata`, `protobuf`, `rules_python` and `rules_rust`. Some belong to fixtures or examples. Inventory membership alone cannot establish which files a particular build includes.

## Repeat the member comparison

Use a clean checkout at an independently verified commit. Review the origin URLs before downloading. Store the original compressed bytes of each `crate`, `crate-extra` and `module` row under its lowercase SHA-256 as the filename in an otherwise empty directory. Set `ARCHIVES` to that absolute directory. The seven `patch` rows are plain diffs and can be verified separately by SHA-256.

Disconnect networking and run the following from the repository root with Bash, GNU tar, gzip, awk, GNU coreutils and `cmp` from GNU diffutils. The comparison is specific to the reviewed tarballs and their simple filenames. It preserves leading `./` and archive prefixes. It checks all 36 archive hashes, including the archive with no matching member.

```bash
set -euo pipefail
export LC_ALL=C
unset TAR_OPTIONS
inputs=docs/inputs
: "${ARCHIVES:?set ARCHIVES to the directory of verified downloads}"
{
  printf 'kind\tartifact\tversion\tmember\tsha256\n'
  awk -F '\t' '$1 ~ /^(crate|crate-extra|module)$/ {print $0}' "$inputs/artifacts.tsv" |
  while IFS=$'\t' read -r kind name version sha rest; do
    archive="$ARCHIVES/$sha"
    printf '%s  %s\n' "$sha" "$archive" | sha256sum --strict --quiet -c -
    tar -tzf "$archive" |
    awk -F / '$NF ~ /^(AUTHORS|COPYING|LICENSE|LICENSE-APACHE|LICENSE-MIT|LICENSE-UNICODE|LICENSE[.]txt|NOTICE|UNLICENSE)$/' |
    while IFS= read -r member; do
      digest=$(tar -xOzf "$archive" -- "$member" | sha256sum)
      printf '%s\t%s\t%s\t%s\t%s\n' "$kind" "$name" "$version" "$member" "${digest%% *}"
    done
  done | sort
} | cmp - "$inputs/archive-notices.tsv"
```

The pipeline reproduced the inventory generated with Python's tar reader. Two negative checks used disposable copies. Changing one expected member hash caused the comparison to fail. Replacing the `rules_kotlin` tarball also failed, even though it contributes no rows to the inventory.

## What remains to review

- **File selection.** The exact, case-sensitive names in the command define the scan. It does not search source headers, generated files or alternate filenames. In particular, `rules_kotlin` 1.9.6 yielded no matching member. Its root `BUILD.bazel` (SHA-256 `f904ee212af2cdf99d5c910f0c8de22da21ca7c9770c0d54f449b2a6d8d7d82b`) carries an Apache 2.0 header. This observation covers that file alone. Keep the module and registry patches flagged for review.
- **Debian.** A separate comparison of all 170 [copyright references](debian.tsv) against the extracted package root matched every resolved package path and file hash. The 139 paths contained 91 distinct byte sequences. Check shared license references and source availability separately.
- **Other inputs.** This scan excludes tool distributions, the embedded JDK, consumer snapshots and generated repository contents. Review their bundled notices and corresponding sources before making any redistribution decision. No dependency bytes are included here. An external reproduction and redistribution review remain [open](../../ROADMAP.md#public-independent-verification).
