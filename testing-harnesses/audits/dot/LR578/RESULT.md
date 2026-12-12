# LR578: file-byte and call trade-offs across request widths

MA1741 re-run on two pinned revisions of the ZeroS3 source (not two independent application families) after native blocked-pack construction. DF77/78 engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Five interleaved pairs per cell. All 3,840 signed responses exact, across 4 KiB and 48 KiB requests, 1 MiB and 8 MiB decoded caches, and repeated bursts.

| Source/width | 1 MiB final file bytes, stock → fit guard | File calls | Handler ms |
|---|---:|---:|---:|
| A, 4 KiB | 425,098 → 136,796 | 12 → 24 | 4.23 → 1.41 |
| A, 48 KiB | 425,098 → 259,064 | 12 → 24 | 4.48 → 2.39 |
| B, 4 KiB | 446,615 → 137,580 | 12 → 24 | 4.74 → 1.50 |
| B, 48 KiB | 446,615 → 258,571 | 12 → 24 | 4.13 → 2.31 |

At 8 MiB all final bursts served without a pack file read with either arm. Cold burst bytes/calls exactly matched in every pair. The 1 MiB break-even savings per extra file call ranged from 13,836 to 25,753 bytes; do not infer underlying storage IOPS from logical file calls. A staged dissimilar corpus and remote-backend replay check generalization separately.

Apply `test-only.patch`, copy `lr578_test.go` into the pinned root Go package, and provide the two raw source files in `../tmp/` matching `raw/input.log`. A is the source-text fixture from LR566; B is the pinned engine itself. Run `go test -short -run '^TestLR578NativeFitGuardHoldout$' -count=1 -v`; do not run these toggles in parallel.
