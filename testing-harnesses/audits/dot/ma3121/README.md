# MA3121 · Pin exact DF95/96 integrated close

Read-only owner: research/next at
`e2a62797afa73f77d7e1a758e43c86e015f99e00`, one parent
`dffa14043a119a0a2a1a353a9da2d2184375c3b7`. Engine
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7`.

All 365 root Go/module blobs matched the owner tree. The engine
plus two new root tests are the only official root changes; 362
existing roots are unchanged. The pristine DF92 fixture is restored
for this proof because the earlier independent fast-suite repair
intentionally used a test-only variant. This is a source attestation,
not a rerun of the owner regression or a branch merge.

DF95 already addresses touch-set hashing and generic searches.
DF96 already addresses optimizer cache pollution and flate writer
churn. The next audit lanes are remaining first-pass retained
trial memory and forward-validation of the independent archive path.
