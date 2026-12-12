# MA1713 | Reserve a reconstruction family's complete probe budget

The stock estimator collects pieces and reads each admitted body's windows until a subsequent body exceeds the remaining budget. That rejected family's partial work cannot affect a returned plan.

Five paired native runs on the B5 authority family (three 2 MiB revisions, two admitted windowed deltas) at a test-injected remaining budget of 63 windows. Stock made 32 probe reads and allocated a median 5,766,352 bytes; checking the aggregate first made zero reads and zero allocations. At the exact 64-window boundary both arms read all 64 and produced the same placement order and before/after estimates. All objects replayed byte-exact. This is a rejected-family result, not a general reconstruction speedup or a reduction in measured physical I/O.

The generator is test-only to compare both paths on the same source. Clean threshold, native B5 relayout and race qualification are separate in MA1714.
