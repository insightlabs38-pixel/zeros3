# MA1913: Exact sketch gains persist through genuinely compressed packs

Independent SSA corpus on pinned DF79. The wide holdout directly builds
seven native 2,600 KiB objects from 64 KiB records, then closes/reopens
before staging indexes. Verified 287 actual compressed records at
the source. Fixed-generation catalog and posting proofs stayed exact.

| Stage | Stock / sieve / four-chain CPU | Wall, stock→four |
|---|---:|---:|
| Wide compressed objects | 154.88 / 88.92 / 78.57 ms | 157.16→81.94 ms |
| Earlier small compressed control | 48.95 / 44.31 / 28.42 ms | 51.57→31.65 ms |

Four rotated sets each. The earlier MA1909 small lane reached 512
compressed records and passed all 12 exact stage comparisons. Its wide
setup generated zero compressed records, was rejected by the stand-alone
test, and is not counted. MA1913 replaces only that wider lane with a
native explicit pack builder. The current visibility pointer is not
modified. Pool/GC allocation variation is not attributed to the sketch.
