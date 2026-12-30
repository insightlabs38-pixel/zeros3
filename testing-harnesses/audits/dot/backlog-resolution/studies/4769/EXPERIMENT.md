# Actual metadata-input trace on repeated original projections

Instrument only native metadata cursor ReaderAt calls in 4768; exclude upfront source proof and data codec phase. 640 complete allocated metadata-block requests, 70,254,592 bytes, six distinct original metadata blocks (one per source). Single-block shared cache lower bound 786,432 input bytes; 2/4/8/16/32 unchanged. Exact 92 selected projection receipts remain unchanged. Existing per-cursor cache scope misses cross-cursor reuse, not a claim of whole-source I/O improvement.
