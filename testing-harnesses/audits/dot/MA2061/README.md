# MA2061: exact rolling dictionary window scoring

Standalone patch against DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Patched engine blob: `f0b7ffe942776b5ce22c1307224a8b33899e0c0c`.
Use the reproduction script to stage a pinned package and verify its blob.
A sorted list of occupied 1 KiB blocks lets both eligible start sequences
advance monotonically. The scorer keeps the old positive score requirement,
cross-base and offset tie order, maximum window, and end-of-source truncation.
It does not change when dictionary coding is enabled.

The isolated [MA2057](../MA2057) probe retained the stock best window and exact
envelope/layout output, with median wall 5–13% lower in three optional
dictionary lanes. This is a local encode result, not total optimizer throughput.
The changed producer closure re-keys O/P plan-cache entries, not the record format.

Qualification: 144 exact release envelopes and ordered layouts match stock.
The standalone scorer agrees on 240 direct seeded score tables. Three
focused and two race tests passed, both Linux builds passed, and the
portable staging script reproduced the exact patched engine blob.
