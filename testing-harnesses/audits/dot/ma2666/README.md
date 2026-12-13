# MA2666: sparse sibling banks for small namespace projections

The dense projection digest arena reserves 2,236,960 bytes even when
empty. Keep populated sibling banks in wide levels while sparse and use
the original contiguous arrays at higher occupancy. Missing banks expose
exactly sixteen zero digests. This is memory layout only: no new hash,
wire encoding, journal entry, or saved format. Promotion is one-way for a
cached projection; rebuilding a small scope can use sparse storage again.

Cold native build allocations, five-run medians:
- 12 keys: 2,243,848 → 27,496 B/op.
- 96 keys: 2,292,584 → 161,800 B/op.
- 512 keys: 2,561,064 → 745,728 B/op.
- 2,048 keys: 3,542,200 → 2,334,688 B/op, but median build time rose 14%.
- 8,192 and 65,536 key dense allocations stayed within 0.15%.

The harness compared every branch reply at both widths with the exact
stock layout, including empty banks, repeated dry/committed transitions,
and sparse-to-dense promotion. Three focused and three race test groups passed, including the signed
namespace control. The separate old-peer executable case was skipped.
Warm dry folds were close. Isolated branch serialization ran slower in
the candidate, but its control bypassed the full query dispatcher, so
do not use that timing to infer a production regression or neutrality.

Base MA2658 `344741835c6bc6940fc14c92275758a88a195155`. Apply the
standalone patch only for further qualification. The large cold allocation
win justifies a mixed-server end-to-end holdout and an exact dispatcher
comparator before adopting the threshold. No default or protocol change
is recommended yet.
