# LR815 · Cost of dropping duplicate sealed-group metadata

[CoFS (FAST 2026)](https://www.usenix.org/system/files/fast26-wang-li.pdf)
uses filesystem-specific immutable image metadata; [DisCoGC (FAST
2026)](https://www.usenix.org/conference/fast26/presentation/bian) uses
discard and compaction for append-only recovery. Test the opposing
tradeoff on ZeroS3: what if we kept only the canonical native authority
frames, rather than duplicating their identity and offsets in a seal?

Do not change the native format. Privately copy genuine DF91 sealed
groups to explicit ext4. Preserve all frame bytes after a deliberate
invalid-header marker, sync full and body-only shadows, verify physical
allocation via stat(2). Compare native validated seal-index reads with
exact-length body scan with every original checksum still enabled. Price
the current growing-buffer fallback as a third diagnostic arm. Require
all ordered rows equal, alternate order seven times and verify all
pages warm or page-cache cold with mincore before timing. Report bytes
requested, not media reads. A format proposal requires a separate
commit-point and torn-tail design; no live group is modified here.
