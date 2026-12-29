# RND-10. Recheck driver failure tests

The test design draws on [Guizo's recheck tests at c9cb1b32](https://github.com/guizo-lang/guizo/blob/c9cb1b32b36cf8adb8e1117a9558fcb20869916d/rattle/bootstrap/recheck/recheck_test.sh) and [rattlelang at eb7b1d69](https://github.com/rattlelang/rattle/commit/eb7b1d6930d766c59d5d03c401fbb6a3e289d3e5), both Apache-2.0. This independent Go implementation imports no code from those forks.

Run on Linux with Bash, GNU userland, awk and Go. From the repository root, use

```sh
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -v experiments/10-recheck-failures/*.go
```

Each case copies the unchanged [recheck driver](../../rattle/bootstrap/recheck/recheck.sh), claim setup, quotation and module helpers into a fresh temporary tree. The Go test executable plays the roles of mount generation, AnTT, antt-core, the MIR listing tool and assembly. The tree has synthetic inputs and empty caches. The script receives explicit tool paths, a private work directory and `KERNEL=both`. The core stand-in checks that argument. No compiler or proof tools are built or run.

The control reaches the final move with a non-executable text marker. Every other case starts with stale output and requires the exact sequence of calls up to the refusal, the expected exit code and diagnostic, an absent destination and no success message.

| Fault | Expected behavior |
|---|---|
| Link in an input cache | Stop before mount generation |
| Claim checker or core failure | Stop before processing the verdict |
| Quotation failure | Propagate failure from the core through the awk pipeline |
| Mismatched MIR entry point or type depth | Stop before backend verification |
| Backend checker or final core failure | Stop before assembly |
| Assembly failure or changed program during assembly | Keep the candidate out of the destination |

The isolated Linux stand passed all 11 synthetic cases in 0.76 seconds. The control published its marker and the ten refusals left no destination or success message.

The test inspects orchestration and publication behavior. Its evidence depends on the copied scripts, host tools, Go harness and simulated stage outputs. Synthetic listings and cache records convey no proof. No actual kernel checks, executable verification or compiler claims follow from this suite. See [the upstream recheck procedure](../../rattle/bootstrap/recheck/README.md) for those trust assumptions.
