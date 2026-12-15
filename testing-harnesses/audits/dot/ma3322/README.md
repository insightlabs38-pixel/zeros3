# MA3322: Stream exact prune frames using the incumbent validator

One frame at a time, preserving the existing grouping, JSON
bytes, per-frame durability barrier, validation and replay
ordering. Generated frames pass the same content validator
without decoding JSON back to the same rows. When encoding
normalizes an invalid UTF-8 string the original parser is
used, retaining its exact result and error.

Passed 24 paired wire/error cases and a native malformed
second-frame test: the first synced frame remains applied,
the invalid one and its suffix do not commit, and live and
reopened history agree. Ten focused groups passed normal and
race, including actual checkpoint interruption, recovery,
active memo eviction and snapshot survival. Both builds passed.

[MA3316](../ma3316/README.md) priced staging on 360,000 rows:
14.65 MB→254 KB serialized payload capacity held concurrently
and 123.57→55.00 MB cumulative preparation allocation. Not
whole-prune disk time or RSS.

Owner `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`;
stamped `6d6e2eedbd6c3e3301b81cb935ecbfe3bf9e7e72`.
[Forward](sealed-df99100-streamed-typed-prune-frames.patch)
and [inverse](reverse-df99100-streamed-typed-prune-frames.patch)
are exact and standalone. Do not stack another stamp.
[Normal](raw/focus.log) · [Race](raw/race.log) · [Builds](raw/build-artifacts.txt)
