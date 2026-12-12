# LR661: smaller aligned slabs allow local physical reclaim
LR649 archive member extents, four constructed neighboring pages per
member. Write exact pages/CRC32C to a single sparse file per object,
keep the earliest slab in each object and punch only the rest in
explicit ext4 test files. Every kept page and tag remained exact
after reopen. Punched regions return empty data and tags.

| Geometry | curl pages retained / total | zstd retained / total |
| --- | ---: | ---: |
| 64 pages per slab | 16 / 88 | 8 / 52 |
| 256 | 56 / 88 | 28 / 52 |
| 512 | 88 / 88 | 52 / 52 |

Curl 64-page slabs 1,503,232→278,528 actual allocated B; zstd
884,736→139,264 B. Paying the extra tag blocks initially consumed
about 3% more than 512-page slabs. Whole-object deletion could
reclaim everything but would not retain the selected pages.
This is deliberate cold slab selection, not a measured policy hit
rate. No punching algorithm added to ZeroS3. A live implementation
would need per-slab accounting and synchronized reads/invalidation.

`go run slab-reclaim.go EXT4_SCRATCH ../LR649/native.log`
