# MA1844: Size physical verification scratch from validated index lengths

Use the same full physical verifier, accepted record lengths, reads,
decode, header checks, and body and record digests. After structural index
validation, size the stored and logical buffers to the largest entry
that needs each one. Raw contexts alias the stored input and native
dictionary decoding already returns its own output. No change to bytes
or digest obligations.

Three paired passes over authentic Go-source-derived sealed packs, with
the incumbent verifier as control. Every call returned the exact known
ordered index and expected pack digest.

| Record shape and packs | Stock allocated | Sized allocated |
|---|---:|---:|
| Raw 4 KiB, 20 packs | 13.54 MB | 8.38 MB |
| DEFLATE 4 KiB, 20 packs | 12.22 MB | 1.81 MB |
| DEFLATE 64 KiB, 12 packs | 10.44 MB | 5.18 MB |
| DEFLATE 256 KiB, 4 packs | 6.29 MB | 5.43 MB |

The 85% saving is for staged physical verification of the small DEFLATE
cohort, not an ingest, scrub, or full repack percentage. Elapsed time
varied, with near parity in two lanes. Native consolidation and a clean
patch with publication/race/build checks are separate.

Reproduce using the adjacent test and generator on pinned DF79 plus
the signed-fixture helper and LR596 corpus.
