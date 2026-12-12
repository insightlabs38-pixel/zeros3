# LR576: learn local raw-range proofs without a pack scan

Baseline: DF77/78 engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Test-only instrumentation, no production or format change.

Local sealed raw records taught the index while their complete decoded bytes were already available and SHA-verified. The test charges proof and bounded index metadata against 32 KiB. The three pinned ZIPs from LR575 are identified by SHA-256 in `raw/input.log`. Fixture files are named `../tmp/rev0.zip` through `rev2.zip` relative to the Go test working directory.

Five interleaved pairs × two cache budgets × four repeated bursts × 72 signed 4 KiB ranges: all 5,760 exact. The patch learned 46 records with 14,784 bytes charged and without extra proof-source file reads. This did **not** reduce measured pack-file bytes: the existing repeat heuristic still wanted whole chunks to populate the data cache. At 1 MiB, the last burst read 6,132,000 bytes in 63 calls in both arms. At 8 MiB both reached zero by burst 2. First-burst handler time rose from approximately 5.6 to 7.5 ms at 1 MiB and 5.2 to 7.9 ms at 8 MiB. These counters are backend file-returned bytes, not physical I/O.

The test-only engine diff applies against the pinned engine. Copy the test into the root test package, provide the pinned files, and run `go test -short -run '^TestLR576LearnRawProofsFromVerifiedRead$' -count=1 -v`. Only run the experiment serially: its hooks are deliberately not a production cache. Do not take this result as evidence for persisting an index or changing defaults.
