# D44-I2 related: lazily allocate LZRC dictionary head snapshots
Independent exact owner DF139 8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. A fresh native cold encoder eagerly allocated three 65,536-entry int32 dictionary snapshot tables even when no dictionary exists. No-dictionary stale generations logically resolve to zero; on generation overflow, reset the live heads directly. Allocate snapshots only for an actual non-empty dictionary, and retain them for efficient subsequent priming. Dropping dictionary, model-only, re-priming and dictionary/empty generation rollover preserve the exact existing semantics. No altered parse logic, candidate depth, match ordering, stored wire format, dictionary economics, decoder or proof requirements.

Actual structured CLDR/CRD bytes, historical source code, scientific values and real compressed wheel; six fresh 64KiB native encoder records per family, exact produced payload and native decoder output. Four ABBA processes and two exact latest owner final focused lanes show identical output hash, raw fallback counts, and transitions / forced-generation-rollover compared with fresh reference encoder. In addition, actual native 96-record dense-cold physical pack with both native dictionary copies has identical 259,568 bytes and pack identity across all six processes.

| Real family | Stock allocation, six fresh encoders (B) | Candidate (B) |
|---|---:|---:|
| JSON | 15,303,568 | 10,584,976 |
| Source | 15,769,000 | 11,050,400 |
| Scientific | 16,264,136 | 11,545,496 |
| Compressed wheel | 16,852,192 | 12,133,536 |

Exactly about 4,718,592 allocation bytes avoided for six never-primed encoders (786,432 B / encoder), 28–31% of this total allocation, not peak heap. Timing varied; dense cold pack CPU comparable. Primed encoders retain existing allocations and behavior. This is scoped memory improvement, not a claim to eliminate the old cold parser CPU bottleneck.

Final independent exact owner source map and producer identity regenerated using DF139 generator; ordinary and outer-retire focused actual blocks and real cold pack plus compiled identity all pass. Targeted real-text transition/rollover and full actual native cold pack race pass, exact pack digests verified. No broad gate or relaxed tests. changes.patch holds only this independently replayable source and derived bookkeeping; source-only.patch and derived-owner.patch separate the two. No cumulative work.
