# LR988: coalesce an archive by WAL page, not transaction sequence

Generate the same eight SQLite-produced WAL panels as
[LR986](../lr986/README.md). Independently DEFLATE 64/256 KiB bounded
groups in chronological or page-major physical order. Preserve all
frame headers and original logical order with an explicit compressed
source group/slot pairing; directory bytes are charged, and every
complete reconstruction matches the original WAL. No persistent table
implementation, random-offset index, physical blocks or device latency.

At 64 KiB and scattered 16 KiB SQLite pages, page-major groups use
62.6% fewer bytes against independent frames and add only 11.5% to
isolated source traffic. This beats the one-hop and two-hop delta
arms on both of those measures on this one panel. For scattered 4 KiB
pages, they save 78.9% stored bytes but cost 212.2% more isolated bytes;
the delta arms read less there. Size alone reverses the choice.
256 KiB extents usually make isolated demand much greater despite
their strong compression. [LR990](../lr990/README.md) verifies actual
ext4 layout and an independently seekable latest group.
