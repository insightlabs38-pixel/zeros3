# MA4964: isolate process-wide remote registration sweep; hold an index

The extracted pinned cleanup loop uses the actual Go sync.Map and its original prefix/retirement predicate. Source-independent controls inject the same visit/result counters. Both normal and race passed five geometries, each eight paired rounds. Wrong-prefix sibling directories, all-local and zero-local controls returned exactly the same retirement keys. No calls mutate registry state during these timed trials; building and maintaining the proposed directory roster is not included.

- 65,536 global / 128 local: visits 65,536→128; exactly 25 stale keys selected by both. Normal wall median 6.107 ms→9.400 µs, 8/8 against both controls. This is a synthetic read-only cleanup tail, not whole inventory reload or fleet prevalence.
- 4,096 global / 4 local: visits 4,096→4; ~148→0.87 µs normal.
- Dense 4,096 all local: no visit reduction. Iterating a prebuilt flat roster can run faster, but bookkeeping, alloc/root lifetime and writer-side cost are unmeasured. The 4-entry ordinary control has no stable timing advantage.

Hold runtime indexing. This has value for very high co-resident inventories, but the benchmark does not establish that common one-store or peer workflows need the extra out-of-band registry. Prove ordinary vs concurrent sidecar registration/rename/lease behavior and bounded ownership before trying it; no change to hot body lookups or existing inventory verification.
