# LR813: copy-free reclaim ceiling

[DisCoGC (FAST ’26)](https://www.usenix.org/system/files/fast26-bian.pdf)
finds physically contiguous garbage ranges and batches reclaim;
alignment and index overhead matter. [ScaleLFS (FAST ’25)](https://www.usenix.org/system/files/fast25-ha.pdf)
addresses victim selection and validity metadata separately, and
shows why approximate costs can safely rank candidates but cannot
establish that a page has no current reference.

For each of 23 frozen group files from MA2755/MA2761, CRC-check and
scan every frame; verify sealed frame rosters, exact offsets and
lengths. Preserve headers, seal/trailer, winners and all tombs.
Compare independent live-page and dead-interval calculations.
A shadow is merely a disposable sparse byte projection checked
for exact protected bytes, not a valid engine reopen or a proposed
writer. No native store file is modified.

All three original snapshots had no superseded frames. Overlay
deterministic counterfactual retirement on the original offsets:
20% or 80% near-even stripes vs equal-sized file-local prefixes,
plus a random 50% control. Of all cases, only 80% clustered short
pins crossed 4 KiB allocation boundaries: 105,280 dead frame bytes
allowed 65,536 physical bytes (16 blocks), while an equally dead
stripe allowed none. The 50% random short-pin case had 65,424
dead bytes and no aligned blocks. Neither source-derived fixture
freed blocks; all 16/64 KiB projections were zero.

Group targets here are small (8/16 KiB), not default-size evidence.
No new record format or discard operation. Any future design must
show actual high-death clustering at the default group size and
explicitly support fallback scanning and deep verify around holes.
