# MA4808: lazy bounded destination mapping for same-store restore

Keep the ordered protocol and fork call sites on stock. Select
only a test-only experimental restore mapping loop. Retain
unsettled suffix mappings across skip/partial replies, stop at
mapping failures, preserve per-entry error order and exact
first index on refusal. Test legacy/paged signed batches,
existing snapshot/session controls, native skip and fallback
traces, and initial refusal of a million-row synthetic input.
Report mapping geometry separately from end-to-end heap/time.
