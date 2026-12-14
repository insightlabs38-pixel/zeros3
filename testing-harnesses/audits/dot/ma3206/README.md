# MA3206 · Fuzzing the composed snapshot indexes

Exact MA3203 stamped engine and fuzz-test companion. Built two
qualifying 4,096-key anchored arenas with long ASCII/UTF-8
prefixes beyond the 255-byte anchor-prefix limit. The oracle is
Go's independent sorted-string insertion rank and equality check.

- Anchored path: 39,920 executions, no disagreement; one new
  coverage input retained under corpus/ for replay.
- Owner snapshot-index target: 9,673 executions, no failures.

Both runs are bounded local test fuzzing. Neither changes production
source or implies that malformed on-disk data was used to bypass
a snapshot proof.
