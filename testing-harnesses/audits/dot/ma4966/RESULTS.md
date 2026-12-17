# MA4966: actual offload sizes can disagree with physical-byte economics

The first fixture was informative: all six small segment packs also held inline metadata, so stock correctly uploaded nothing and still read all 18 bodies. A separate lawful loose-write/explicit-compaction fixture made six real leaf-only cold packs. Both ordinary and race produced the same remote shape and exact 52-body readback after verified uploads and reopen.

| Real offload | Physical bytes | Objects | Illustrative 128 KiB billed-floor bytes |
|---|---:|---:|---:|
| Stock distinct prune cohorts | 472,016 | 6, sized 63,556–81,692 bytes | 786,432 |
| Existing arrival-only control | 472,657 | 1 | 472,657 |

The illustrative billed footprint is 39.9% lower **even though physical bytes rose 641**. The floor is a scenario from LR1220, not a real provider charge. The arrival-only arm uses a stock test control, not a proposed globally different cohort rule; it may retain expired payload later. A promotion study must price actual retention/prune/rewrite effects and class configuration. No deployment change, cost forecast, or inference that metadata packs should be uploaded.
