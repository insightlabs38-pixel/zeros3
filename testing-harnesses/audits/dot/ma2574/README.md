# MA2574: verify notification pruning against the new DF88 drain

Read-only prototype based on d393d9458c. DF88 extends the earlier
epoch tracker to drain both demand and background work; settlement
still only observes background epochs. A background completion
within an active epoch cannot satisfy either predicate. A demand
completion only matters when demand reaches zero. Compare both
observers with duplicate stock and preserve the admission fence,
timers and close semantics. This isolated control does not prove
native I/O or justify modifying the active owner's branch.

Both focused and race suites passed. At 2,048 pre-admitted
background plus 2,048 demand completions, the stock observers
woke roughly 3,900 times before either class was done. The lean
variant never woke early, and existing background settlement
returned while shutdown still correctly waited for admitted
demand. Keep separate from the lifetime correctness patch.
