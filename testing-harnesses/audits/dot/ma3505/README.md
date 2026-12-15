# MA3505: shard a growing exact recovery without changing default bounds
The default exact owner profile still refuses more than 1,024 files.
An explicit --shard I/N requires the same immutable overlay commit
and assigns sorted target paths to disjoint deterministic subsets.
Each invocation is independently capped at 1,024; 2 to 16 shards
are allowed. The status explicitly names a shard, never a full
checkpoint. Finish every shard before launching the native queue.

A synthetic over-cap 1,201-path fixture retained the unsplit
refusal and split into 601 plus 600. The actual read-only current
checkpoint checked all 908 blobs unsplit and again in two halves
of 454, with no fetching, writes or test reruns. The next larger
audit can choose capacity without dropping historical evidence.
