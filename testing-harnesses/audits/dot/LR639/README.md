# LR639: measure the rewrite cost after one historical promotion

Repeated the LR638 exact restored part and used a signed
loopback proxy to count actual pack/bundle response and upload
payload bytes, independent of remote client restarts.
No header/control traffic was counted. Applied the existing
minimum-misplacement thresholds only inside the fixtures.

| Family | Default get / put during rebalance | At 15% get / put | Exact read after 15% |
| --- | ---: | ---: | ---: |
| curl | 25.23 / 12.60 MB | 0.71 / 0.69 MB | 688,128 remote bytes |
| nginx | 7.35 / 3.66 MB | 7.35 / 3.66 MB | 0 remote bytes |
| zstd | 14.10 / 7.00 MB | 0.79 / 0.69 MB | 688,128 remote bytes |

Default and 5% were identical in these fixtures: the promoted
685,073-byte part became locally readable at the cost of
rewriting about 16.80 / 4.95 / 9.46 MB of pack files.
The 15% policy deferred one source pack on curl and zstd,
and those promoted parts still read remotely. Nginx's promoted
share exceeded that threshold. Local allocations, exact current
GET, and deep verification are recorded separately. This is not a
cost estimate for real S3, nor a recommendation for one threshold.

Reproduce like LR638 with the LR639_EXT4 path and
TestLR639PriceHistoricalPromotionRebalance. The benchmark uses a
local signed endpoint and disposable stores only.
