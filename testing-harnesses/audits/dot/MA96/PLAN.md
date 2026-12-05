# MA96: exact Snappy fragment prediction and replay

Match every original strategy and hash-table profile byte for byte. Compare independently: bounded input loads without padding copies, word-at-a-time match ends, equivalent little-endian CRC32C hash, compare-only wrong-predictor fragments, and direct known-profile replay without intermediate allocations. Verify native producer fixtures and controls, actual physical fragment lengths and CRC profile, full ranges and signed reopen. Preserve explicit fallbacks and decline any production format change.
