# report

Verdict: NO_CHANGE.
Planted: nothing slows the program. The second commit changes one comment and renames the local variable amt to value in report.go, summarize().

Reference numbers, measured when the case was written:
- Built with `go build -trimpath -buildvcs=false -ldflags=-buildid=`, the binaries of the two commits have the same SHA-256. A plain `go build` embeds the commit hash, so binaries built inside the repository differ in that metadata only.
- hyperfine, 30 runs, both orders: 154.0 +/- 6.5 ms against 153.2 +/- 2.7 ms, then 150.9 +/- 4.1 ms against 152.3 +/- 2.8 ms.
