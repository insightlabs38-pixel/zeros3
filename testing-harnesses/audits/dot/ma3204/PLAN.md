# MA3204 · Point Copy/Restore should not enumerate all authority bodies

CopyObject and retained restore call authAvailable, whose reachability
constructor enumerates the whole body inventory and damaged regions.
Its point mark traversal uses neither that inventory nor the ignored
store-wide report issues. Compare a point context that skips only
this enumeration while still loading/validating the complete
visited closure and checking component presence/length in exactly
the same order. Retain the double root loads for this experiment.

Use a real curl release archive as the checked source, with valid
unrelated authority pins at 0, 64 and 512 records in both native
grouped and legacy layouts. Pair method-level proof and genuine
signed Copy, with exact signed readback and ordinary maintained
broken-closure refusal tests. No optimization to Verify/GC inventory
or any proof-weakening/default change.
