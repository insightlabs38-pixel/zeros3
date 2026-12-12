# LR649: full restore on real history at a shared transfer limit
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Actual curl
and zstd archives, stock 512 KiB history placement, two alternating
pairs per lane. The same MA2017 grouped pipeline restores the same
protected artifact to a fresh destination in each arm. All 24 stores
passed full deep verification (18 and 11 historical roots) and exact
current replay without a remote dependency.

| Family | GET count stock → grouped | Extra bytes | 80 ms delay, stock vs grouped |
| --- | ---: | ---: | ---: |
| curl | 22 → 4 | 10,648 (+0.085%) | 617–621 vs 342–500 ms |
| zstd | 13 → 2 | 6,524 (+0.093%) | 407–533 vs 211–214 ms |

At 20 MiB/s aggregate and 80 ms, curl pairs disagreed (1,157→1,038
ms, 1,094→1,241 ms); zstd won both (673→549, 662→605 ms). No-delay
pairs also disagreed; one zstd stock outlier was 682 ms. The request
benefit is robust here; do not infer a universal latency gain.
The proxy shared a software byte-rate budget across all responses.
First-byte and bandwidth policy are controls, not real-cloud times.

Use MA2017's dispatcher and both support tests plus LR642 helper.
Set `LR631_CORPUS` and `LR642_EXT4`, then copy this test into the
pinned package and run `go test -short -v -run '^TestLR649ReleaseHistoryRestores$' -count=1`.
LR652 models the ordinary pack extents logged in this receipt.
