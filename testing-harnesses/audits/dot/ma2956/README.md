# MA2956 · Remove the extra frame copy from bounded regroup

The verified two-pass reader now gives the current borrowed payload
to the owning group buffer. The group buffer writes the identical
header and CRC before allowing the next read. Compare only bounded
variants here; MA2955 separately compared framed bounded with the
retained-vector baseline.

Across 512, 2,048 and 4,096 many-piece bodies, direct framing used
approximately 9.7% less total allocation in all 15 matched runs,
with essentially the same already-bounded sampled live heap.
Paired elapsed was mixed (1.04×, 1.16× and 0.88× respectively);
do not present it as an unconditional speedup, or multiply these
ratios by MA2955's comparisons.

Identical final group bytes, reports, group syncs and ext4 footprints,
144 signed reads, and 96 additional signed reads through two actual
abrupt process exits. Keep experimental; MA2957 directly compares
both bounded variants with the retained-vector implementation.
Replay: `bash ma2956/run.sh`.
