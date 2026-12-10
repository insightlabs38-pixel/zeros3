# MA1026: translated DEFLATE read/space tradeoff survives packed native replay

Across real jq/nginx gzip releases, all 4,320 signed native ranges and 30 signed whole reads matched after archive/reopen. Values are p95 bytes actually returned by local pack ReadAt for 4 KiB queries, and ext4 file allocation of the pack files. Rates do not describe device/WAN bytes. All modes use existing verified raw/relative frames.

| Arm | jq 4 KiB pack bytes / pack space | nginx 4 KiB pack bytes / pack space |
| --- | ---: | ---: |
| Relative baseline | 582 KB / 1.688 MB | 1,131 KB / 1.589 MB |
| Existing direct/raw | 67 KB / +60.2% | 121 KB / +60.8% |
| Fallback if source work >16× estimated savings | 454 KB / +4.9% | 700 KB / +29.1% |
| Fallback if source work >64× estimated savings | 479 KB / +1.2% | 1,131 KB / +0.3% |

Raw is a strong read-cost bound, not a practical universal space choice. Neither fixed guarded rule buys useful p95 reduction within a small common space budget on both families. Do not promote. Test choosing existing raw frames under an explicit whole-closure spending bound (MA1028) with held-out signed offsets, including ordinary stored control. No persistent format or default changed.
