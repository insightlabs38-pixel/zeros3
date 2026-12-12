# LR561 | Learn from last-reference expiry, not latest key update

[MINOS, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf), §4, measures realized invalidation as feedback into a constrained stream assignment; [SepBIT, FAST 2022](https://www.usenix.org/system/files/fast22-wang.pdf) uses update intervals as a predictor. ZeroS3 differs from both: one record can have overlapping current, archived and snapshot references, and reappearance after GC can change deduplication and ingest bytes.

Reproducible model (not a ZeroS3 or device result): 24 tracks, 72 epochs, four traces, equal per-arm pack size/copy cap per scenario. Compare mixed, a fixed known-role split, last observed key-update gap, and a two-lane feedback probe based only on already observed final-reference expiry. Charge both ingest (including re-ingest after reclamation) and compaction, plus a fixed per-pack framing charge. Assert surviving exact identifiers after every epoch.

- With one retained prior version, pinned rollback traffic used model write units 8,606 mixed, 8,146 last-gap, 7,566 expiry-feedback. But feedback increased peak from 995 to 1,024 and packs from 17 to 25. The value is not free.
- Changing the cap/retention to 97/0 reversed that result: 7,910 mixed vs 8,430 feedback. Under cadence drift at 155/1, feedback had higher writes than last-gap; it improved them at 245/2 but at higher peak residency.
- Dropping the cost of re-ingest would wrongly favor the fixed split on reused values (155/1: fewer rewrite units, but 10,191 total writes vs 9,738 mixed).

Do not add an age classifier or copy MINOS coefficients into ZeroS3 from this model. A practical native test must record admitted bytes, actual final-reference deaths, signed replay, pack count, peak disk and rewrite/re-ingest separately. Start with cadence and snapshot retention as separate held-out factors; do not infer expiry from a new key write.
