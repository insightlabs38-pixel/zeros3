# MA4172: split ZN7 cold storage geometry from decode windows

MA4156 explicitly disables the verified, decoded and window caches and sees
5.8–6.5× more historical pack traffic at 4KiB than CDC. A ZN7 logical tensor
window (often 64Ki elements) is not the same as the authority container's
32KiB physical records. Compare 8/16/32KiB payload pieces for identical
encoded container bytes, and separately 16Ki-element logical windows,
including the combined arm. Stockize all other options and preserve normal
planner/proof validation. Smaller logical windows must be priced with the
same window that the apply arm encodes; a refused selection is a result.

Replay exact signed newest and direct verified historical output in normal/race
on the MA4156 immutable data. Observe pack file reads and independently count
full packed-record payload reads attributable to the selected container's IDs
versus all other verified reads (base/metadata/etc.). Report actual ext4 and
piece counts. No format change, warm-cache generalization, device latency
claim, or default promotion.
