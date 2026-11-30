# Frozen DF12 confirmation catalog

The development evidence uses Lua tar and three constructed histories.
The exact locality and closure oracles passed. Lua retained 1,134,592 B
under plain CDC, 450,560 B under the native delta planner and
966,656 B under the full locally parsed tree. Fine leaves retain more
reusable payload, but their standalone cross-version compression and
structural overhead still trail native deltas. The ordinary fixed-arity
tree over the same leaves reached 962,560 B.

Reconstructing exact longer islands across the fixed landmark boundaries
was added in development to distinguish excess fragmentation from the
cost of detaching the source. It uses centered seed landmarks, verifies
all bytes of greedy maximal matches to the oldest visible release,
projects interval boundaries back to that pivot, then places detached
fragments. Each seed retains four pivot offsets. Fragments are capped
at 128 KiB, and unmatched gaps keep locally defined leaves. A separate
tree arm factors shared multi-fragment islands into immutable concat
records. It may group matching pivot prefixes when the spans are
compatible. Neither form names the original pivot object as a dependency.

The flat islands improved Lua to 618,496 B, with 520,192 B after
retirement. On the edit/move control they reached 561,152 B compared to
557,056 B for native delta. The tree placed additional metadata on Lua
for no better payload reuse. The selector's model was corrected to
canonicalize equivalent coarse bytes and keep raw coarse spans which
are also eligible leaves. This does not change the first development
choices.

Confirm the entire registered three-release M4 tar, BusyBox ELF and
MDN JSON histories. Include a compressed M4 arm as an entropy control
with the native explicit-header archive reader. Use plain native CDC,
native delta, DF3 mixed, flat small or regular leaf cuts, coarse,
fixed hierarchy, locally parsed hierarchy, weighted selective descent,
and aligned islands with and without tree nodes. Use the reduced matrix
in the compressed arm as pinned in the test. Exact published contents
are never recompressed. Independent acquisitions use the same pinned
hashes, reversed panel/arm order. Take actual allocation at visible,
snapshot and pruned stages. Signed reads come from the native engine.
Opt-in nested concat seeking is enabled for structural candidates;
it follows verified child recipes, reuses normal source verification,
and restricts traversal to unframed concat branches and bounded work.
