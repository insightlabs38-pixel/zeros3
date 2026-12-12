# LR646: existing persistent cache on DF80/DF81
Current base: `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Uses unmodified current engine including DF80 strict budget/reservations.
Actual signed local endpoint and ext4 regular-file allocated blocks,
with existing curl/nginx/zstd release histories from LR631.

For each history, three fresh store opens, each with an exact signed read
of the promoted archived version. The same per-family result repeated:

| Limit | First backend payload | Payload per fresh reopen | Extra ext4 allocated |
| --- | ---: | ---: | ---: |
| Off | 688,128 B | 688,128 B | 0 B |
| 64 KiB | 688,128 B | 638,976 B | 53,248 B |
| 2 MiB | 688,128 B | 0 B | 692,224 B |

The 2 MiB cache retained 42 pages after fresh reopen, and all subsequent
signed reads hit disk. The 64 KiB lane kept three pages. This reproduces
LR643 on the new engine; it does not diminish the rewrite traffic
comparison (LR647) or guarantee protection against intervening scans.
No patch or default change.

Copy the test into the pinned package. Set `LR631_CORPUS` to the pinned
archive directory and `LR646_EXT4` to an ext4 scratch. Then run:
`go test -short -run '^TestLR646CurrentPersistentCacheAfterHistoricalPromotion$' -count=1 -v`.
