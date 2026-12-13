# MA2846: standalone small-pack exact digest-map reuse guard

Only the repeat checker on packs of at most 512 rows may discard an
oversized reusable exact map. The guard also requires measured previous
map occupancy to be much larger than the current collision-candidate
count. It preserves the first-repeat diagnostic, complete digest
comparisons, record bytes, CRC, and every pack layout. Wider packs
and normal small-map reuse stay on the existing behavior.

The V1/V2 pack anchors matched exactly, including V2 under race,
with 36 exact signed responses. Six focused groups passed normally
and under race, including a wide-to-tiny native worker sequence,
ordinary repeat-error equivalence, and tier lifecycle. Both Linux
builds passed and producer closures stayed unchanged. The source-
stamped patch reapplied with zero fuzz.

[MA2844](../ma2844/README.md) measured the diagnostic trim arm; the
25% benefit was for a specific wide-to-tiny sequence, not whole-store
startup. [Patch](sealed-small-pack-digest-map-reuse.patch) ·
[Exactness](raw/byte-proof.txt).
