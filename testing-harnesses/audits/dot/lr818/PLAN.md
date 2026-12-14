# LR818 · Do absolute reclaim floors beat the narrow all-live guard?

LR817's spotless-only exception stopped idle churn but did not
materially reduce active overwrite-era copying. The broad live-data
denominator reduced copies but retained significant extents and
tomb debt. Price a narrower alternative: hold record-only groups
with less than 8 or 32 KiB of dead body frames. Groups that have
ever had a tomb still take the current path. No new chunking,
serialization, durability or classification changes.

Same nine pinned LR817 traces, strict independent replay, three
no-write maintenance calls. Report modeled byte copies, allocated
blocks, uncollected tombs and eligible debt. The floor is measured
in dead body frames, not a promise about ext4 space released.
Decline a new default unless it helps active traffic across several
lanes without noticeable lingering space. Native MA2906/MA2908
remain independent of this experiment.
