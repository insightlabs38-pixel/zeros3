# LR908: separately compiled CDC gate on true signed fresh stores

Pinned OpenWrt ext4 and SquashFS images, raw and gzip. Three
stock/direct/stock native pairs, fresh store each; all 36
ordinary and four race signed object readbacks and physical
footprints matched exactly. Direct gating selected raw
ingest windows, not a single gzip window.

| Input | Stock A / direct / stock C medians | Direct relative to faster stock, by round |
|---|---:|---:|
| ext4 raw | 295.71 / 263.21 / 279.55 ms | −42.7%, −5.8%, −16.6% |
| SquashFS raw | 263.84 / 209.32 / 255.45 ms | −17.9%, −15.6%, −20.6% |
| ext4 gzip | 42.03 / 36.28 / 39.96 ms | −6.9%, +0.7%, −6.8% |
| SquashFS gzip | 41.44 / 35.61 / 39.70 ms | −8.4%, −10.3%, +8.2% |

The six raw wins are promising, but four of six gzip controls
were also faster with no gate selected. The direct binary
always ran in the middle, so ordering/cold effects explain
some of the apparent gain. Do not select a default. LR912
reverses ordering on DF103 and adds an independent corpus.
