# LR555 | Cumulative epoch placement through actual rollbacks and retention

Run six stock write/prune/repack cycles from pinned source archives and fixed-size catalog parts, with two real catalog rotations and release sequence 0,1,2,1,0,2 (reactivating earlier byte-identical content). Keep one prior version per key throughout. Compare mixed epochs, release epochs with one catalog class, and release epochs plus individual catalog families. All 1,116 signed live parts and all final packs on every cycle verify.

| Layout | Cumulative replacement writes | Final allocated pack bytes | Final pack count | Highest pre-repack allocated bytes |
|---|---:|---:|---:|---:|
| Per-period mixed | 8,101,651 | 11,866,112 | 3 | 15,650,816 |
| Release epochs, one catalog class | 4,353,492 | 11,886,592 | 6 | 15,663,104 |
| Release epochs and catalog families | 145,804 | 11,894,784 | 7 | 15,663,104 |

The best layout cut cumulative **host replacement writes** about 98%, but held seven versus three physical packs and finished 28 KiB larger. This repeats the single-pass directional benefit under retention and rollback on one structured corpus, not a general traffic forecast or device-level WAF result. LR556 checks longer-run small-pack fragmentation and an existing bounded consolidation policy; no automatic placement or format change.
