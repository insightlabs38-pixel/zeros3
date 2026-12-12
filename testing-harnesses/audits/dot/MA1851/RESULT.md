# MA1851: Combined DF79 raw and plain carry patch

One standalone patch for DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`.
It merges the reviewed [MA1831](../MA1831/) storage portfolio,
[MA1855](../MA1855/) serial/parallel raw scratch, and [MA1839](../MA1839/)
bounded DEFLATE carry verification scratch. This supersedes those
overlapping patches when porting the full carry set; do not stack them.
The dictionary coverage and deep verification changes remain separate.

Exact zero-fuzz reapplication, unchanged producer output sums, one
regenerated source stamp. All 17 focused and 16 race tests passed,
plus Linux amd64 and arm64 builds. Native exact tests exercised the
serial/parallel raw lanes and compressed payload transport, staged
limits, private descriptor lifetime and publication, locator merges,
serving fallbacks and signed reopened ranges. No full suite.

The patch keeps the existing layout, hard stage budgets, digest checks
and force/visibility/retirement order. Consumer tests are the MA1831 set
plus the Go tests in MA1855 and MA1839. Do not add isolated component
speedups; an independent aggregate paired benchmark is separate.
