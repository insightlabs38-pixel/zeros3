# LR1136: minimum transient space for independently replaceable packs

Current sources: [MINOS full prepublication, FAST '27](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf)
§§3.3–4 distinguishes a lifetime-grouping oracle's limited optimization
goal from its observed-invalidation online policy. A ZeroS3 version
or shared record is not dead at its next overwrite: snapshots, backup
pins and dedup references can retain it. Treat observed reachability
cuts, not ingress age, as the signal. [ByteTier full prepublication,
FAST '27](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf)
§4 aggregates foreground writes to reduce alignment padding; its
cross-pool staging isn't comparable to deleting an old native pack.
[DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf)
§4 separates aligned discard from compaction and logs discard state.
In-place hole punching does not preserve ZeroS3's authenticated pack
bytes and is not a candidate here.

Model only: each independent replacement allocates `next` before
freeing `old`; no overlapping transactions. To minimize peak bytes,
do net-non-growing replacements in ascending `next` order, then
net-growing replacements in descending `old` order. Any adjacent
pair ties or improves in that order: its relative peak is
`max(nextA, nextA-oldA+nextB)`; the pair's final usage is order-invariant.
It follows by adjacent exchange. Cross-pack replacement with shared
output cannot be represented as independent jobs, and needs a
separately priced transaction with its own copy-before-delete overlap.

Run `node peak.js`. All 3,072 deterministic fixtures matched exhaustive
permutation search. In 2,137 the schedule reduced modeled peak versus
input order. This is not an empirical space saving or a new GC policy.
MA4630 follows the measured physical survivor cases using bounded
copy-before-release batches, though it does not integrate a live reader
transaction or replay recovery.
