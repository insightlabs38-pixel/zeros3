# MA84: CLI parity publication and model front-end parsers

Active. Primary DF40 source 71441eebdf2d614abc7c912fd19a150460d65c1b, exact contiguous lines 121049–122070 (CLI dispatch and complete Safetensors and GGUF parsing/seams). Explicit ancillary code: parity encode/restore/install, full pack validation and stage publication in section 4. DF41 remains active; no protected branch writes.

1. Native parity install: test lazy staging after a reconstructed stripe. Verify the complete sidecar and complete original or reconstructed pack. Quantify zero healthy staging bytes, damaged prefix reread, exact backup, no output on invalid sidecar, and preserved lock/fsync/no-overwrite behavior.
2. Native parity create: determine whether verified scan bytes can feed sidecar computation without another body traversal. Preserve sequential bytes, footer validation, compressed/dictionary records and no output on error. Compare user+system time and byte counters on real packs.
3. Safetensors and GGUF: audit header token allocations, redundant index/order copies and small ReaderAt calls. Compare exact ordered metadata, tensor names/ranges, caller contracts and rebuild or representation receipt on authentic fixtures before selecting anything.
4. Record failure/control behavior, reject speculative changes, and reserve MA85 at DF40 122071 unless a new closed baseline warrants per-symbol remap.
