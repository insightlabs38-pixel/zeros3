# MA2850: publish real packs with a large existing inventory

After MA2849's snapshot checks, compare stock vs its identical-path
placebo vs the signature column in actual V2 pack publication. Seed
4,096 valid tiny sealed packs outside timing, then publish 96 verified
stages including a controlled repeat lane. The timed scope maintains
the existing fsync, rename, pack proof and locator behaviors.

Require old-reader snapshot length, exact pack counts and IDs, byte
aggregate, verified reopen and exact signed reads. Measure memory and
worker time separately; do not discard the real I/O overhead from
this reported timing or confuse it with whole HTTP upload latency.
