# Anthropic Rattle source recovery

Snapshot taken on 2026-12-28. Source commit [3237c1496bb7566637d2bacf51c67d8c984d4e56](https://github.com/anthropics/rattle/commit/3237c1496bb7566637d2bacf51c67d8c984d4e56) has tree 9493ee9075eac51400db09d3dbdb5c37357a0a0f. The original commit was unsigned. Preserve the separate trusted hashes for the bundle and compiler package.

The bundle includes HEAD and the only upstream branch, main. No tags, gitlinks or LFS pointers were found. Pull request refs are excluded. All upstream license and attribution files are in the original tree. The license inventory hashes names matching LICENSE, COPYING or NOTICE with optional extensions. It is not a redistribution opinion for separately downloaded dependencies.

## Restore into a new directory

Download the six individual assets from the [preservation release](https://github.com/glebvmx/rattle/releases/tag/upstream-2026-12-17-3237c1496) (including SHA256SUMS) into one directory and run from there. Use an empty destination. Only the file protocol is needed.

```sh
set -eu
echo "fa278176acfcc651877b3cdf29c80e47433e6beb6a974fc0a8b3618c1eef5081  SHA256SUMS" | sha256sum -c
sha256sum -c SHA256SUMS
export GIT_ALLOW_PROTOCOL=file
test ! -e recovered
git init -q --initial-branch=main recovered
git -C recovered bundle verify "$PWD/anthropics-rattle.bundle"
git -C recovered fetch "$PWD/anthropics-rattle.bundle" refs/heads/main
git -C recovered switch -C main FETCH_HEAD
test "$(git -C recovered rev-parse HEAD)" = 3237c1496bb7566637d2bacf51c67d8c984d4e56
test "$(git -C recovered rev-parse HEAD^{tree})" = 9493ee9075eac51400db09d3dbdb5c37357a0a0f
git -C recovered fsck --full --strict
git -C recovered show-ref --head | awk '{print $1 "\t" $2}' | sort | diff -u upstream.refs -
(cd recovered && sha256sum --quiet -c ../licenses.sha256 && sha256sum -c ../build-inputs.sha256)
```

## Compiler from the existing release

The original [amd64 Debian package](https://github.com/glebvmx/rattle-rnd/releases/tag/compiler-0.1.0-git3237c1496) is available separately. Download it from the linked release and verify its SHA-256 before extraction. To verify the executable without installing or running it, extract it into an empty temporary directory.

```sh
set -eu
test ! -e package
echo "172a04715f6b81da1eb25130a6d928dc976da7d3830767499f71b110fd500505  rattle_0.1.0+git3237c1496-1_amd64.deb" | sha256sum -c
dpkg-deb -x rattle_0.1.0+git3237c1496-1_amd64.deb package
echo "f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  package/usr/bin/rattle" | sha256sum -c
```

The source kit restores the Git tree. It does not include the external bootstrap dependency closure. Offline building, proof checking and production suitability are unconfirmed. Upstream describes Rattle as an unaudited research preview. Use an isolated environment for trusted inputs.
