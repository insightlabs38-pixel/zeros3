# MA2896 — Qualified adjacent older-group dedup on closed DF91

A repeated older group sequence conveys the same membership; its frame
still decrements that group's live bytes before the list check. Only
adjacent duplicate membership is omitted. Whole-group removal and
outside-history tomb retention see the identical set. Serialized
groups, live index decisions and CRC behavior are unchanged.

Seven focused groups passed normally and under race, including
native repeated-history compaction on ext4, grouped/legacy and
concurrent controls, and producer identity. Both runs retained the
same 192 older memberships, compacted three groups into the exact
MA2892 group tree, and served all 64 signed ranges exactly. Patch
reapply and Linux amd64/arm64 builds passed.

[Standalone patch](sealed-df91-older-group-set.patch) ·
[Byte proof](raw/byte-proof.txt) · [Builds](raw/build-artifacts.txt).
[MA2892](../ma2892/README.md) gives the repeated-history workload
and 22% lower group-index reload CPU; that is not a blanket GET claim.
