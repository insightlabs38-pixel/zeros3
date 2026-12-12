# MA1788: inline pack writer for promoted unknown-length streams

DF79 test-only comparison of stock loose writer (0), MA1786 pooled probing with stock asynchronous pack writer (2), and the same packed output using the existing inline writer (3). None of the variants skips file sync, pack validation, directory sync, or namespace publication. Inline is restricted to the experimental unknown-length path, not known-size or background writers. Four rotated three-way ext4 repetitions. Tests verify PUT ETags and signed survivor reads after expiry/reopen. Cases include 6 × 16 MiB in 4 KiB fragments, and the medium and bursty mixed cohorts.

| Lane | Allocated bytes, median stock / async / inline | After-expiry allocated disk, stock → inline |
|---|---:|---:|
| 16 MiB | 10.06 / 10.12 / 4.57 MB | 24,588,288 → 16,953,344 B |
| 384 KiB | 4.63 / 7.30 / 4.03 MB | 6,037,504 → 3,358,720 B |
| Mixed | 5.61 / 13.52 / 3.89 MB | 8,544,256 → 5,111,808 B |

The synchronous writer saved allocated bytes over asynchronous in every paired run. The large packed arm beat loose elapsed time in all four pairs; inline versus async wall time remained mixed (0.79×, 0.96×, 0.97×, 1.37×). Smaller arms were noisier still, so do not generalize to every payload or client count. Shared/late-expiry controls remain those of MA1787. No product change.

Reproduce: MA1785 then MA1786 then this generator on disposable pinned source, gofmt, add the root test, `go test -short -v -count=1 -run '^TestMA1788UnknownLayoutLifecycle$'` with **GOTMPDIR** on ext4.
