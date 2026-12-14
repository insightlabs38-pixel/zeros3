# MA2897 · Qualified fused authority group seal

**Select independently on closed DF91.** Fuses seal index serialization,
CRC calculation and the final tail into one initialized write buffer.
The bounded reservation and unfused fallback remain. Durability,
index ordering and on-disk format are unchanged.

- Full patch: `sealed-df91-group-seal-fusion.patch`, relative to
  DF91 `9bbd2c9effb105864808a303958a8ee83587a633`.
- Incremental patch: `sealed-incremental-group-seal-fusion.patch`,
  relative to the exact MA2889 output; do not apply both.
- MA2891 isolated 84 ext4 durable seals against qualified reservation:
  paired median wall 0.863× (6/7), CPU 0.542× (6/7), allocated bytes
  0.309× (7/7). This is seal cost, not object-write throughput.

Fresh normal and race qualification each reproduced the same file
tree after 24,000 records, two sealed groups, and all 96 signed reads.
Group defaults, faults, layout and producer identity passed. Both
Linux targets built. See `raw/byte-proof.txt`,
`raw/build-artifacts.txt`, and replay with `bash ma2897/run.sh`.
