# LR62: exact native reference-spool geometry and temporary storage cost

## Direction
MA101 cut record-writing/reading allocations. MA106 cut component-copy allocations. MA107 found the native unsigned integer stream is highly concentrated at one to four bytes. The on-disk *temporary* reference spool still pays a fixed 14-byte header per emitted reference (position, stream, class, length) before the token bytes. Investigate how much of that is preventable without modifying any published bytes, trust assumptions, or writer budgets.

## Research and experiments
- Broaden primary full-text search across contemporary byte-oriented integer/bitmap/selector coding, lightweight metadata layouts, segmented writers and compressed temporary runs. Include classic exact Stream/Masked VByte controls and several recent studies. Use official full copies in the cloud browser and separate literal paper reproduction from limited ideas.
- Capture actual append positions, deltas, stream and class IDs, token widths, spill/rewind access and backing file sizes across native DEX/CLR and adjacent releases. Do not benchmark an invented uniform distribution as the target. Preserve existing input/record work budgets as logical charge even if physical bytes shrink.
- First compare baseline temporary bytes and CPU to a small exact inline delta/length header and an independently framed grouped/tagged alternative. Price boundary tags, block index, log flushes, repeated rewinds, seeks, sparse versus dense runs, and generic I/O failure semantics. Don't let a codec reduce error visibility or accept an incomplete run.
- No persistent schema change or external service. Native output, cut list, ordered component wire, fresh old/new benchmark and credible capacity reporting required before calling a patch useful. If physical bytes improve but encode or repeat replay doesn't, preserve the price and keep the default unchanged.
