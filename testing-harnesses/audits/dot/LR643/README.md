# LR643: persistent read cache also serves repeated promoted-version reads

Pinned DF79. After restoring the same 685,073-byte historical
part, issued its exact signed current GET through three separate
store and remote-client opens without any new tier placement.
All three source cohorts have the same measured pattern.

| Disk cache cap | First backend bytes | Each later fresh reopen | Added local ext4 bytes |
| --- | ---: | ---: | ---: |
| 0 | 688,128 | 688,128 | 0 |
| 64 KiB | 688,128 | 638,976 | 53,248 |
| 2 MiB | 688,128 | 0 | 692,224 |

The adequately sized **existing** persistent cache serves
repeated reopened reads with the same local allocation as
the separate LR641 hot pack in these fixtures. Below that
working set it still reads remotely. This does not make
cached pages a local tier primary or improve the rewrite
cost of an explicitly requested full rebalance. Use the
cache result to avoid proposing a new feature merely to make
repeated reads local. Retention and eviction are separate risks.

Both ordinary exact signed GETs and deep verification passed.
Reproduce with LR643_EXT4, the LR631_CORPUS fixture archives,
and TestLR643PersistentCacheAfterHistoricalPromotion on DF79.
