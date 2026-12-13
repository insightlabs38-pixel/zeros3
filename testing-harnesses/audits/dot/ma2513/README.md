# MA2513: reuse exact namespace window membership

The preview derives both a transfer list and an exact missing set in
planning. The worker then clones the list and map whenever any previous
window delivered data, even when those keys are disjoint. After transfer
it separately rebuilds the same set. This method extracts the exact
stock assembly and tests lazy filtering and reuse independently, with
release and wide controls, unchanged ordering and exact memberships.
Both inputs remain immutable. Native qualification is separate and must
preserve partial transfer, failure, and report semantics.

Result: all 108 arms matched order and set memberships. On the release
disjoint lane stock allocated 71 KB, lazy filter only 27 KB, and the combined
path zero. Sparse and half-overlap still improved (71→44 KB and 57→44 KB).
Fully overlapping lanes were similar. The 32,768-entry disjoint control
went from about 3.7–4.0 ms/4.28 MB to 0.39 ms/zero in this method. These
numbers exclude network, payload and new roots. The two changes together
are worth a native interaction check; lazy filtering alone regressed the
sparse lane and is not a standalone recommendation.
