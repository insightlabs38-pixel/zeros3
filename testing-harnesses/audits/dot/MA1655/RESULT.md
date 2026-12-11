# MA1655 | Qualified bounded segment entry staging

Pinned base: `research/next` at `6f3505b4ce112793e6ea6245bd2485b0f8933416`; engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.

The active segment scanner retains the existing small-slice append through 1,024 validated records. Larger scans stage ordered entries in 1,024-row blocks and flatten once into an exact-size slice. No advance estimate from segment length; physical payload sizes do not reserve index slots. Existing checksum, prefix and duplicate checks remain in the same order.

- Actual DF75 owner fixtures: 256 and 3,182 confirmed units, 513 and 6,365 scanned records. Exact entry capacity on the large fixture and identical authenticated units; four independently signed reopened response bodies matched per run.
- Four focused tests, three race tests, both Linux builds; producer checksums unchanged, source identity re-sealed, and zero-fuzz application reproduces the tested source.
- MA1650 measures the block change in isolation; MA1653 measures it with the exact digest filter through whole reopen. This artifact is the clean standalone block patch, not the combined bundle. No disk format, new default setting, or whole-workload throughput claim.
