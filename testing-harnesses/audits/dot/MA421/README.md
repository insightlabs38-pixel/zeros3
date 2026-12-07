# MA421: stream executable restart construction

Replace the full list of rewritten sites with one merged invalid interval and the final offset array. Preserve the legacy shared scan cursor: even an unusually long invalid span adjusts only its first crossed block, with the same 16-bit saturation. This isn't an attempt to change restart behavior in such cases. An independent reference and 90 native dense/staggered cases preserved every restart offset.

Native 17.1 MB executable normalization allocated 23.32 → 9.06 MB, median 65.16 → 58.37 ms. Canonical bytes and full recipe/table bytes matched the old normalizer. The B9 restore-edge and DF45 gates passed. Reproduce on MA414 with the included tests and native candidate, using MA421_TOOL_BINARY for the Go binary.

The selected chain uses all four executable patches after MA415; the original native-candidate.patch stays available for isolated experiments on MA414. Use the cumulative qualification receipts in MA422 for the exact selected source.
