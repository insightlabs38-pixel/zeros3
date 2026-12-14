# MA3131 · Real releases did not benefit from corrected tail pricing

Applied the actual DF95/96 optimizer and archival finalizer to two
pinned curl and three pinned libarchive tar payloads, stock and
corrected arms. Each chosen plan was separately repriced both ways
using fresh forecast state. Verified the same emitted decisions and
applied record/piece shapes, and all 50 post-reopen whole/range reads
across the four lanes.

Both repricings were identical on both fixtures. Physical ext4
allocation, pack and loose allocation, and actual rewrite plus
compaction bytes were also unchanged. Curl allocated 6,422,528 B and
wrote 5,571,573 finalizer bytes in both arms; libarchive allocated
11,685,888 B and wrote 10,237,706 in both. These numbers describe
two frozen families at the tested policy and do not show a benefit
or regression on stores with other surviving pack tails.

Keep the current optimizer policy; MA3130's 774 ordered shape cases
still identify a real estimator discrepancy. Do not present the
arithmetic correction as a production storage win, and do not tune
the current depth or economics to force one on these releases.
