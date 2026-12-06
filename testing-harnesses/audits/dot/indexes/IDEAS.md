# Deferred ideas from recent DF44 overlay work

- **DOT-20261206-LAYOUT:** Build byte-group locator boundaries directly in
  MA198's streaming decode and the native run writer. LR131 saved 1.25 MiB
  retained at 4M rows, but transient dense table still existed. Need
  newly published, compacted and restarted run tests before selection.
- **DOT-20261206-SPLIT:** Separate sparse cache pages from trailers only
  with versioned cache filenames and actual cold-stripe controls. LR133
  saved physical blocks on random slots but cold within-stripe latency
  regressed. Not an authoritative format change.
- **DOT-20261206-REUSE:** Refill physically allocated, invalidated slots
  under the new budget without reserving fresh blocks. First prove the
  allocated extent still exists under eviction/lifecycle and compare
  stat pressure and miss behavior using ext4; do not infer allocation
  from a missing/torn integrity marker.
- **DOT-20261206-PRIORITY:** Choose cause-specific transport priority,
  not unconditional whole-bundle merge. LR132 showed parallel short
  GETs can beat one large merged GET under warm/banded workloads.
  Test demand order, per-key budgets and exact immutable identity.

## DOT-JNL-04: price replay debt separately from a full generation rewrite
LR136 found J2 hot updates grow a 1.63 MB tail with only 64 dirty rows, but
more frequent full checkpoints write multiple megabytes and don't pay back
at an ordinary restart cadence. Explore reusing base generation pages when
unchanged or sealing a bounded immutable tail layer over a verified base.
First experiment: price page reuse and expected restart cost on the exact
J1/J2 traces, keeping the prefix/last-frame binding and atomic swap proof.
Don't reimplement a layout in active upstream DF46/DF48; compare first.
Confidence high on workload distinction, low on a reusable-page design.
