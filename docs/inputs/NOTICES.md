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

## Tool distributions

On 31 December 2026 the second maintainer host checked 21 public files against [artifacts.tsv](artifacts.tsv). These included the Rust channel manifest and 20 distributions. The [tool notice inventory](tool-notices.tsv) records 216 member paths with 67 distinct SHA-256 values. It keeps identical files in different distributions separate.

| Distributions | Paths | Coverage |
| --- | ---: | --- |
| Bazel 9.3.1 | 8 | Three outer files and five in `A-server.jar`. The search also covered `jrt-fs.jar`. |
| JDK inside Bazel | 64 | The JDK `release` file reports 25.0.2. The index includes all 62 files under `embedded_tools/jdk/legal/` across 14 modules, plus `ASSEMBLY_EXCEPTION` and `DISCLAIMER` at the JDK root. |
| Rust | 107 | 37 in six installer archives, 35 in six Bazel archives and 35 in six additional [cache observations](README.md#bazel-cache-coverage). The additional archives do not establish which components the build used. |
| Go 1.27.5 | 37 | 21 LICENSE, 15 PATENTS and one AUTHORS file. |

### Check the tool inventory offline

1. Select the `tool` and `rust-*` rows from the artifact table. Store the original bytes by SHA-256 and verify all 21 hashes before reading archive contents. Match the six installer and six Bazel URLs and hashes to the 2026-08-15 Rust channel manifest. The 15 and 20 August rustfmt XZ archives share a filename. Substituting the earlier file for the later one failed the digest check.
2. Read the tarballs and the Bazel executable as archives without installing or executing them. Read both JARs inside Bazel as ZIP files. Match the last path component against the following case-insensitive expression. Also include files below `/licenses/` in tarballs and the JDK files described above.

   ```text
   ^(license|licence|copyright|copying|notice|authors|patents|unlicense|disclaimer|assembly_exception)([-.].+)?$
   ```

3. Exclude the compiled class `A-server.jar!/com/google/devtools/build/lib/packages/License.class`. Join the first three fields of each inventory row to the artifact table. The `area` column distinguishes the outer Bazel ZIP, JDK, nested JAR, Rust and Go. Split nested paths at `!/` to read the inner member. Compare the uncompressed byte count and SHA-256 for each path, preserving case and archive prefixes.

Python archive readers found 217 candidates. A second read with GNU tar and Info-ZIP reproduced all 217 member hashes before the class exclusion. This second check used the original path list. It verifies the selected bytes and cannot detect omissions in the selection rule.

## Debian shared license files

On 31 December 2026 the second host resolved **372 of 373** named file references in Debian copyright notices. The [shared file inventory](debian-common-licenses.tsv) lists 16 names. Fifteen resolved to 12 files, including three names that are symbolic links.

**One missing path.** Line 50 of `usr/share/doc/gzip/copyright` in `gzip` 1.13-1+deb13u1 refers to `/usr/share/common-licenses/GFDL-3`. The paragraph is headed `GFDL-1.3+-no-invariant`. The extracted root and `base-files` 13.8+deb13u8 lack that exact name. The package supplies `GFDL-1.3` and a link from `GFDL` to it. The inventory keeps `GFDL-3` marked `MISSING` without substituting either path.

### Repeat the comparison offline

1. Start with the [verified package archives](PUBLIC.md#signed-packages-and-offline-environment) and their extracted root. From the 170 [package rows](debian.tsv), group by `copyright_package` and verify each `usr/share/doc/<copyright_package>/copyright` against `copyright_sha256`. Read each of the 139 paths once, even when distinct paths share identical bytes.
2. Count literal `/usr/share/common-licenses/` references followed by a filename on the same line. Match `[A-Za-z0-9-]+([.][A-Za-z0-9]+)*` in the C locale. Expand the single brace list in `libffi8` into `MPL-1.1`, `GPL-2` and `LGPL-2.1`. Exclude eight mentions of the directory alone. The 117 paths with named references contribute to `occurrences` on every match and to `copyright_paths` once per name per path.
3. Use `dpkg-deb --fsys-tarfile` on the pinned `base-files` archive. Compare the 23 regular files and three link destinations under `./usr/share/common-licenses/` with the extracted root. For each referenced name, record the target basename, uncompressed byte count and SHA-256 of the target bytes. Check the missing reference directly in the pinned `gzip` archive.

An offline scan with Python and a separate pass with GNU grep, awk and tar agreed on the referring paths, line numbers, names and target hashes. Both used the same package set. This counts explicit file references only. It does not determine which terms apply to a distribution.

## Debian source packages

The [source file inventory](debian-sources.tsv) maps the [170 binary packages](debian.tsv) to 91 source packages by suite, source name and exact source version. Each row records a path relative to the Debian archive root, the byte count and SHA-256 from the source index.

| Suite | Binary packages | Source packages | Files | Bytes |
| --- | ---: | ---: | ---: | ---: |
| trixie/main | 156 | 86 | 279 | 362,048,553 |
| trixie-security/main | 14 | 5 | 17 | 239,912,299 |

### Check the source indexes

On 31 December 2026 the second host verified the [same two InRelease records](PUBLIC.md#signed-packages-and-offline-environment) with `gpgv` and Debian archive keyring 2025.1. It checked the codenames, dates and security expiry, then downloaded both `main/source/Sources.xz` files by hash. Both lengths and both SHA-256 values per suite matched the signed records.

| Codename | Sources.xz SHA-256 | Uncompressed Sources SHA-256 |
| --- | --- | --- |
| trixie | `b449439c113900c8607c1005f7a1ec0704d0f3b7376ba312b2150c79e4e4e06c` | `bf5985d42584fc9c4459e0413bd78c40ee9683021f0e8bfb2423567711dd1766` |
| trixie-security | `2dced865bab24dfea492023721be9ca699f4d2bac7c1db2bca7567a9a185c70a` | `e394d2ccc618919a1958907de5abeef9bf55204c9e47fb25e0f382b6b8fe4cf8` |

1. Use `https://deb.debian.org/debian/` for trixie and `https://deb.debian.org/debian-security/` for trixie-security. After verifying the applicable signed records, append `dists/<codename>/main/source/by-hash/SHA256/<Sources.xz digest>` to the matching root. Check the compressed index before decompression and the uncompressed index before parsing.
2. Locate the binary in the same suite's verified `Packages` by name, version, architecture and SHA-256. Read the source name and parenthesized version from `Source`. Use the binary name or version for each omitted value. Keep epochs and source version suffixes intact.
3. Match exactly one `Sources` stanza by suite, `Package` and `Version`. Check that `Binary` lists the binary package. Join `Directory` with each filename in `Checksums-Sha256` to obtain the inventory paths. Use the archive root for that suite when retrieving the files.

### Check the source files

On the same date all 296 downloads returned HTTP 200. Sizes and SHA-256 values matched the source indexes for all 601,960,852 bytes. A second offline comparison with awk and GNU `sha256sum` reproduced the inventory from the two indexes and verified the files.

For each source package, check its single `.dsc` descriptor against the index before reading it. Compare `Source` and `Version` with the inventory and check the relevant binary names in `Binary`. Compare the descriptor's `Checksums-Sha256` entries with the other files in that source package by filename, byte count and hash. All 91 descriptors matched, accounting for 205 other files. Use the exact source version even when it differs from the binary version, as it did for 18 packages.

The [missing gzip reference](#debian-shared-license-files) was already present in `debian/copyright` inside `gzip_1.13-1+deb13u1.debian.tar.xz`. Its bytes matched the binary package's copyright file. In `base-files_13.8+deb13u8.tar.xz`, the three `base-files/licenses/GFDL-*` files (1.1, 1.2 and 1.3) matched the files in the extracted package root.

These checks establish availability at retrieval under the Debian archive signatures. Mirrors rotate and signed metadata expires. The host did not independently verify uploader or upstream signatures, rebuild Debian packages or assess redistribution rights.

## What remains to review

- **File selection.** The exact, case-sensitive names in the command define the scan. It does not search source headers, generated files or alternate filenames. In particular, `rules_kotlin` 1.9.6 yielded no matching member. Its root `BUILD.bazel` (SHA-256 `f904ee212af2cdf99d5c910f0c8de22da21ca7c9770c0d54f449b2a6d8d7d82b`) carries an Apache 2.0 header. This observation covers that file alone. Keep the module and registry patches flagged for review.
- **Debian.** The earlier comparison matched all 170 [copyright references](debian.tsv) across 139 paths and 91 distinct byte sequences. Review the [missing gzip reference](#debian-shared-license-files) and the terms for any files selected for redistribution.
- **Other inputs.** The inventories exclude consumer snapshots and generated repository contents. Check source headers, alternative filenames, corresponding sources and the notices required for the components actually shipped. No dependency bytes are included here. An external reproduction and redistribution review remain [open](../../ROADMAP.md#public-independent-verification).
