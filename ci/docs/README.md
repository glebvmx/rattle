# Documentation checks

From the repository root in a full clone, run the same offline checks as the `Baseline inputs` job.

```sh
export GOPROXY=off GOTOOLCHAIN=local
go test -count=1 ci/docs/*.go
go vet ci/docs/*.go
go run ci/docs/main.go
```

The checker reads committed Git objects at HEAD. Untracked files cannot satisfy links. It checks the [fork README](../../README.md), including its logo, workflow badge and exact original text, and relative paths and heading fragments in fork Markdown. It also checks the former fork name in scripts, CI and other fork files. The historical rename and the two explicit negative test inputs are preserved.

Use ATX headings, single-line inline Markdown links and images, or quoted HTML `href` and `src` attributes. Use ordinary fenced examples for text that should not be treated as links. The checker models this subset of GitHub Markdown. It does not render pages or inspect reference-style links, external fragments or all possible Unicode heading IDs. Continue the [visual review](../../CONTRIBUTING.md#supply-evidence).

For tracked symlinks, the checker reads the target from Git and rejects cycles, absolute targets and traversal outside the tree. For links to source files it checks bounds on fragments such as `#L12-L14`.

## External audit

After independently reviewing the revision and outgoing URLs, run `go run ci/docs/main.go -external` from a credential-free environment outside GitHub Actions. This optional command checks public HTTPS pages on github.com, rattle.onle.gs and releases.bazel.build without redirects or credentials. It prints the result, HTTP status and URL, one row per distinct request. Exit status is nonzero if any check does not pass.

HTTP 404 and 410 mean the page was unavailable to the public client. Preserve documented historical evidence, including the [Guizo run](../../docs/ECOSYSTEM.md), and investigate before editing. Quota responses, network errors, unreviewed hosts and inconclusive HTTP responses are reported separately. They cannot establish that a resource disappeared.
