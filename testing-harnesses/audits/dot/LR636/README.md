# LR636: existing rebalance offloads small histories without a code change

Same small source pieces and versioned keys as LR634. Direct
offload found zero candidate packs. The existing tier rebalance
splits live metadata, active content and historical content by
their policy; its ordinary verified offload then publishes cold
payload packs. The source stores use real ext4. Measurements
sum allocated blocks over regular files, excluding directories.

| Source | Local before → after, default tiers | Bytes sent to remote object |
| --- | ---: | ---: |
| curl | 16.86 → 4.30 MB | 12.60 MB |
| nginx | 4.98 → 1.35 MB | 3.66 MB |
| zstd | 9.51 → 2.54 MB | 7.00 MB |

Default tiers keep current data hot and move histories cold; this
shifted 73–74% of local allocation in these fixtures. Explicitly
making current data cold too left 0.08–0.13 MB locally and moved
nearly all payload bytes to the remote, with a different read
tradeoff. The observed improvement is local disk reduction,
not global storage savings. All current bytes matched and deep
verification of every reachable body succeeded. Existing workflow
only, no production recommendation for remote or policy changes.

Reproduce on the pinned DF79 package with this test, LR631_CORPUS
pointing to the original twelve tarballs pinned in LR631, and
LR636_EXT4 pointing to a writable ext4 directory. Run
go test -short -v -run '^TestLR636PolicyRebalanceSmallHistoryBeforeOffload$' -count=1 .
