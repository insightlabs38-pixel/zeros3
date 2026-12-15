# MA3538: actual current audit recovery above the unsplit limit
At immutable audit commit f80bbc67d7abb451b67277b5d711b7d8af330740,
the DF104/105 profile selected 1,031 files. The ordinary planning
command correctly refused the 1,024-file cap. The two deterministic
pinned check-only shards verified 516 + 515 exact Git blob hashes.
No source was downloaded or overwritten and no completed tests ran.

For later recoveries, use the same exact overlay ref for every
shard, with each shard below the original cap. Check every shard
before launching native work. The published script and history
are unchanged by check-only verification; this receipt does not
assert that a separate cloud machine was provisioned.
