# MA1207: distributed spare bands trade edge hits for interior hits

**Hold policy; do not default more bands.** Swapped in the held-out
SQLite archive, overlapped it with curl, retained the warm zlib peer.
Three repeats per cap/shape/version across 168 stores, 12,432 exact
signed reads plus final deep checks. Two, three and five bands each
preserved the peer and caused no active-scan eviction. Compared bands
use the same spare-slot capacity and checked write path.

At 3 MiB, three bands reduce SQLite's median interior bytes from
491,520 (two bands) to 393,216, but add 49,152 at the prefix and
81,920 at the tail. Curl interior doesn't improve with three bands,
and five cut it from 622,592 to 540,672 while adding 180,224 prefix
and 262,144 tail bytes. Every prefix and tail median at both caps
favored two bands over the more distributed variants. Fixed placement
cannot select the next useful region in general. Keep head/tail and
striped modes as reproducible policy research, not production patches.
