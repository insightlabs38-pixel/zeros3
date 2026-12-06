# LR136: Checkpoint more often only when restart debt warrants it

**NEGATIVE_WITH_EVIDENCE for a default change.** Larger journal tails are
real, but full checkpoint rewrite is too expensive for ordinary restart
frequency. The 256 KiB and adaptive cadence remain reproducible controls,
not patches. Locked source: closed DF45 plus audit MA208,
f8976ac61baa5a5674842479571ec7b778a34e245c6816d9c68a11a356138b21.

Actual ext4 J1/J2 stores, 4,096-object published V4 baseline, 48 matched
2,048-write cases, and six independent-seed 8,192-write J2 cases. Hot
updates use 32 keys; mixed contains new and overwritten keys; distinct
adds new keys only. Adopted generations and latest cursor agreed in
all 1,728 native shared opens with 70,848 exact payload checks.

| Case / policy | Last replay bytes | Expected sampled reopen | Extra checkpoint file bytes |
|---|---:|---:|---:|
| J2 hot 2,048, stock | 1,632,029 | 15.79 ms | 0 |
| J2 hot 2,048, 64 KiB | 44,626 | 11.79 ms | 9.84 MB |
| J2 hot 2,048, 256 KiB | 58,970 | 12.69 ms | 2.52 MB |
| J2 hot 8,192, stock | 6,528,123 | 40.05 ms | 0 |
| J2 hot 8,192, size-aware | 235,879 | 22.03 ms | 16.92 MB |
| J2 mixed 8,192, stock | 5,961,514 | 39.12 ms | 0 |
| J2 mixed 8,192, size-aware | 98,242 | 21.67 ms | 13.02 MB |

Hot J2 had only 64 distinct object/history overlay rows even after
8,192 writes. Row count and replay work should be priced independently,
but 18 or 14.5 equally weighted opens over the respective long runs
would be needed to repay the measured 323 or 253 ms of checkpoint-only
wall time. That simple model omits overlap, device writes and future cost.
At 2,048 J1 operations the gains were small or noisy; several variants
never published on the distinct case. A one-seed longer pass supports
mechanism transfer, not a new production default.

Read [five full papers](SOURCES.md), [reproduction](REPRODUCE.md) and
[all raw metrics](raw/summary.tsv). This is warm in-process StoreOpenShared,
not a power-cut, crash-frequency estimate or physical I/O experiment.
Next: cheaper immutable-page/tail reuse only if independent of current
upstream; keep exact prefix binding, generation validation and atomic swap.
