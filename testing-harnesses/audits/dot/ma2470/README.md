# MA2470: independent clean Verify planner patch bundle

Apply only the qualified typed stale-bound heap (MA2462) and the flat group layout (MA2469) to the same immutable DF87 preview engine. Regenerate the exact combined diff and prove reapplication byte-for-byte; rerun focused report/proof checks and targeted race tests. Do not add the separate no-reuse planning, representation-job selection, ring-reader, cache-policy or remote-prefetch experiments. This preserves useful patch code with no implied additive timing or readiness. No upstream writes.

## Result
The exact combined candidate is f9bf06fc082c68c8e10aba8b850c7a97362f0c18. Both components applied with zero fuzz; regenerating and reapplying the combined patch produced the same bytes. Six focused native proof/report tests and three targeted races passed, including the existing serial comparison and post-scan reread control. Re-qualify after DF87 freezes; neither full-suite qualification nor additive performance was measured.
