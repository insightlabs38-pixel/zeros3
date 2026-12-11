# MA1618: opt-in multipart page workspace without changing format

[Apply this patch](multipart-page-workspace-df7374.patch) to
DF73/74 `6a060cad098a2347326645d02fff33bf072a0d93`,
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
Reserve exact encoded page capacity, compare/read expected-size
pages through private scratch, and build one immutable hex
digest slab per verified leaf. Size mismatch still takes the
original bounded read. All page bytes, digests, validation,
durable writes, layout, and opt-in rules remain unchanged.

[MA1614](../MA1614/RESULT.md) and [MA1616](../MA1616/RESULT.md)
measure 82% lower writer and 62% lower reader cumulative allocation
at 32,768 refs in file-backed isolated tests. These are not
whole-upload latency or physical-size claims. [LR531](../LR531/RESULT.md)
found a separate format-width change can lose page reuse; not taken.

The final code passed actual duplicate signed uploads, J2 restart,
exact page identity and roster (168 refs each), full completion
hashes and six signed ranges per mode. Independent three-leaf
round trip, exact producer seal/table, three normal/two race
tests, zero fuzz, Linux amd64 and arm64. Separate from other
DF73/74 patches; regenerate one combined source seal if porting.
