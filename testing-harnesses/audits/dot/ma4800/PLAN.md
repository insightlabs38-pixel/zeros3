# MA4800: bounded snapshot restore index

Test the ring based on LR1162 from the untouched DF123/124 owner.
Preserve the snapshot existence witness after an earlier commit,
DF100 fallback/rewitness, serial commits, DF121 batched prefixes,
both local and remote exact signed outcomes, regular/race and
retire-all. Catch empty, width 1, width greater than snapshot,
full wrap, final partial ring and mod-overflow bounds. Check
synthetic million-row pointer allocation independently; do not
infer end-to-end restore time or total memory savings.
