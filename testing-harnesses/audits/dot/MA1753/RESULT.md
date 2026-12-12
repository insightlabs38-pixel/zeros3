# MA1753: validate only the requested authority closure for copy and restore

DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the adjacent engine patch with `patch --fuzz=0 -p1`.

Use the same closure-walk state without assembling the whole authority inventory that only whole-store reachability uses. Existing body loads, causal fallback, exact per-component size checks, root verification and metadata publication are unchanged. Whole-store mark still constructs and verifies its inventory as before.

[MA1750](../MA1750/) on a B5 body plus 192 unrelated live pins measured 2.11 MB→0.30 MB allocated and 5.43→0.35 ms for 12 isolated availability checks. The ordinary B5 control measured 0.51→0.46 ms, and every measured arm also produced an exact normal copy. These are not end-to-end copy or restore timings.

Five focused checks, four race checks, both Linux arches, exact patch application, and producer identity. Native checks include body-only copy/restore, base preservation under history pruning, and exact legacy/grouped copies after reopening.
