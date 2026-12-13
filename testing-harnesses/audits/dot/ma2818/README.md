# MA2818: combined writer and active-segment reservation

One source-stamped patch composes [MA2810](../ma2810/README.md) with
[MA2814](../ma2814/README.md) on the same pinned base. It reserves memory
for a different purpose in each path: bounded ordinary index encoding,
and enough contiguous index capacity to append the existing seal footer.

- Compared with the earlier native anchors, the V1 compressed publish,
  V2 dense ordinary publish, and V1/V2 dense segment seals were file
  byte-identical. This includes repeated V2 publish/seal under race.
  The six proofs contain 60 exact signed responses.
- Eight focused groups passed normally and under race, including
  concurrent reads during rollover, current mixed-segment reopen/upgrade,
  and producer identity. The optional old-binary subcase was skipped.
- Both Linux builds passed; ARM was compile-only. The clean patch
  reapplied with zero fuzz and the producer closures did not change.

This is a composition and exactness result, not a new performance matrix.
Do not add the standalone savings or infer a change in write order or
durability. Use this combined patch instead of stacking the two individually
generated source stamps. [Proof](raw/byte-proof.txt) ·
[Patch](sealed-pack-writer-and-segment-reservation.patch).
