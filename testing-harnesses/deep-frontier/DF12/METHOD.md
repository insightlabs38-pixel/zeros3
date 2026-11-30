# DF12 mechanism and cost model

## Interior invariance and adversarial caps

For a gap i, the centered landmark decision depends only on the hash ranks
at offsets i − r through i + r. Each rank refers to 32 original bytes from
that gap. An edit or move that preserves this whole window preserves the
decision at the moved coordinate. Two true landmarks within r positions
would each have to precede the other under the same total order on ranks
and rightmost positions, so their distance exceeds r. This also holds for
equal ranks. Forced cuts may be closer.

A deque inserts and removes each rank at most once, in O(n) time and O(r)
temporary space, in addition to the emitted cuts. A maximum gap is filled
backward from its terminating landmark or object end. The suffix beyond
the last full 32-byte q-gram adds at most 31 bytes to the final leaf. A
periodic, constant, or monotone rank neighborhood can force an arbitrarily
long run of artificial cuts. An edit near the right edge may shift all
those forced cuts. The algorithm gives no adversarial constant
re-synchronization guarantee. For independent continuous ranks, a
position is a true minimum with probability 1/(2r+1). Rolling ranks are
correlated, and this probability model is only a scale heuristic.

The second and third levels apply the same centered decision to stable
child digests, with radius 4 and maximum fanout 24. Full tree depth is
at most three representation records. Offset relabeling preserves
interior groups under the same rank-neighborhood condition.
A representation serializes each child digest, exact output length,
and a second 32-byte identifier for a derived child. Those costs cannot
be inferred from an asymptotic signature-grammar size.

Against flat leaves, a tree over identical byte boundaries inherits the
same unique leaf closure. Its only possible storage improvement is in
the representation and pack overhead above those leaves. Under a
separable metadata price, a shared group can pay when repeated copies
of its flattened references cost more than its record plus its repeated
parent references. At low repetition or small groups, the extra
derived child digest, record and index often dominate. Native pack
compression and filesystem rounding can move this point.

## Paying for shared refinement

A canonical syntax is chosen for each digest of a coarse span. The catalog
offers that span as either one stored record or a derived node over fine
leaves. Selection implies retention of all fine leaves. For each group,
the benefit is the raw record price minus the derived record price and
its extra root-edge bytes. Each leaf has a nonnegative retention cost.
A source-to-group arc charges omission of a positive benefit. A
group-to-sink arc charges a negative benefit. A selected group forces
its required leaves with arcs larger than the sum of all positive
benefits. Leaf-to-sink arcs price each leaf once. A cut cannot profit
by violating a dependency.

Canonical raw coarse digests also found as a fine leaf are kept raw,
with their leaf cost treated as sunk. This fixes that subset of
the catalog and keeps the implication model valid. The optimum is exact
for the remaining fixed catalog with independently priced records.
The native pack's physical objective has separate root compression,
pack dictionaries, file block rounding and staging/carry costs. Compute
it through real publication, packing and GC rather than the cut value.
Five hundred randomly generated small catalogs compare the cut value to
exhaustive refinement selection.

## Exact islands

The pivot is an original visible release. Seeds are locally selected
32-byte grams; a digest lookup suggests at most four pivot positions.
Each proposed match is independently verified byte-for-byte, extended
right and left toward the previous target endpoint, and kept only if
it covers at least 1 KiB. A deterministic greedy selection gives
nonoverlapping target matches. The union of mapped boundaries partitions
the pivot into records used directly by every applicable target. Break
long regions at 128 KiB. Unmatched parts keep locally parsed raw leaves.
The tree arm can replace a span of two through 24 of those fragments
by one immutable concat node, which can also be referenced as an exact
matching interval in the pivot.

This construction is a finite one-pivot heuristic. It cannot find all
repeated spans, can discard better overlapping matches, and can create
dust when several projected endpoints nearly coincide. The per-seed
extension work is bounded by four postings times the length of the
selected match, or four times the minimum useful match when all
possibilities are rejected. Target matches do not overlap. A
long run with too few locally selected seeds can be missed. No
optimality claim applies to its parsed catalog.

## Native read and lifecycle

The compiler uses existing concat and authority records. Full closure
proof binds logical identity and all exact immutable components before
publication. The experimental sparse path skips disjoint child
subtrees and follows only authenticated recipes of matching lengths.
It accepts unframed concat branches, enforces the existing recipe
depth and independent visited metadata/bytes budgets, and protects
small leaves with the standard whole-record digest verification.
Overlapping virtual leaves use native verified subreads. A partially
overlapped child is bound by the proved root and its authenticated
recipe rather than by rehashing its entire reconstructed output.
Whole reads retain native end-to-end identity checks.

Discovery still scans ordered members in each selected recipe, so depth
alone does not bound all access work. Indexed offsets could cut the
navigation term at the price of extra allocation. These experiments
also charge selected-leaf hydration, actual packed fetches, proof,
and retention. Snapshot and post-expiry checks verify exact storage
closure. Native transfer and scoped repair use existing engine
protocols.
