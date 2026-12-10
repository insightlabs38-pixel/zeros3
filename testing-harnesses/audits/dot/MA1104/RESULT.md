# MA1104: optional bounded repeat admission on the clean cache

[Add-on patch](parquet-repeat-admission.patch) applies after MA1103. A lazy per-store 128-slot full-digest history adds about 5 KiB only when used; purge clears it. Existing cache limits and eligibility checks are unchanged. The observation can be lost in a slot collision but cannot admit a different digest in its place. This is a separate architecture choice, not required for compact replay.

Signed cold, hot, scan and return runs kept exact data across all 12 producer-distinct metadata roots. No one-off root entered the derived cache; hot roots were retained or readmitted under normal generic eviction. Deep Verify did not reuse serving metadata. Both scoped tests passed under race and strict producer identity, and zero-fuzz reconstruction matched the signed-check source. [MA1102](../MA1102/RESULT.md) records the underlying mixed-trace economics; no standalone CPU claim here.
