# MA3031 · Bounded exact reduction in full/delta verification

The reader uses the same bounded exact chunk accumulator as
the writer, but only after each original manifest check. The
real occurrence count, canonical final sort, payload hashes,
footer, EOF and staged import callbacks are unchanged.

Shared full verification allocated 28.15→25.82 MB (−8.3%),
paired CPU 0.926× vs A/A 0.995×. Shared delta allocated
39.04→36.87 MB (−5.5%); delta timing was noisy. Unique
controls had essentially unchanged allocation and mixed timing.
All 72 full/delta reports matched, import-format and portable
restore oracles passed. This is verifier/reader evidence,
not a universal importer throughput claim.
