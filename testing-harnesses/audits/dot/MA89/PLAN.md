# MA89: Exact Parquet page and range replay

1. Check prefix output, empty ranges, ordered worker failures, short writers, seek-vs-run consistency, and byte accounting. Use benign local test writers/readers; no change to authenticating components.
2. Compare bounded value allocation, predicted dictionary index reuse, and filling/counting levels during one bounded pass. Use raw input artifacts from MA88 and real-world shape differences, not single synthetic measurements.
3. Test segmented output without concatenating headers into new full-page slices; retain strict range bounds, exact per-segment proof and signed output. Compare serial vs parallel bounded admission and failed read order on hard codecs. Charge asynchronous scratch bytes and allow serial fallback.
4. Preserve independent evidence and optional variants. MA90 resumes DF40 line 126836 (Parquet delta and encoder).
