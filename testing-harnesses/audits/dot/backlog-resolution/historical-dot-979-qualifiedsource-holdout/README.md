# Unit 979 — 967 scan-local memo overlapping all-replaced holdout

This is a focused qualification reference on the final independently replayed 967 source (DF171 owner plus only 967 native patch), not an additional accepted patch or cumulative source. Initial 967 dense control used disjoint key ranges; this fixture uses four actually published 4,096-key snapshots with different interleaved keys per generation, overlapping min/max ranges and no same-key reuse among adjacent snapshots. Confirm original snapshot/native current bodies and full deep/reopen, complete roots, concurrent reads/deletion/lifetime and exact memo accounting. Compare direct stock vs scan-local root construction CPU on the same verified native descriptors; actual retained memory should stay unchanged. This specifically tests the potential needless merge scan when key ranges overlap but all rows changed. No other changes.


Exact original historical artifact sha256: 61d182142a20e9c27bef1434b60b89564f8f8d6884df480a55e9c2d9c2b6c5d4. Independent study or checkpoint; not a cumulative patch.
