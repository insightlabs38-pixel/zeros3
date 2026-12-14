# MA2894 · Hold direct seal replay against qualified reservation

Use the already-qualified MA2889 reservation, not the original
unreserved decoder from MA2890. Full read-only store reopen plus
authority refresh used an exact 24,000-record ext4 store, seven
alternating pairs and 336 exact signed ranges. Deciding locations,
history membership, and the entire physical group tree matched.

Direct replay cut allocated bytes 7.1% in all seven pairs, but
paired median CPU rose 5.7% (2/7 wins), wall rose 12.2% (3/7 wins)
and allocation count was unchanged. Do not select a second parsing
pass over the reserved decoder on this evidence. The earlier
compile-only attempt is not a measurement. Replay `bash ma2894/run.sh`.
