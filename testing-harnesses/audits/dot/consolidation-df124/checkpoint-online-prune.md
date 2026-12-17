# Online prune checkpoint and late journal debt

Native commit `5a7d534f05a049c5d4627ce3853c15eb0e41ff42`. The synchronous publisher used by online maintenance had a separate completion path from the ordinary background worker. It now hands late byte debt to the ordinary worker only if its own build successfully advanced coverage. It does not wait for that new build, and the existing auto/close/replay/backoff guards still apply. No changes to journal frames, prune selection, checkpoint bindings or thresholds.

The test runs the actual online keep-last prune path and pauses its first checkpoint after capture. At a lowered 8 KiB byte-debt threshold, 32 multipart create/abort pairs arrived while publication was busy. The incumbent made one publication and left 41,919 bytes; the candidate made two and left zero in ordinary and ext4 race. With no late writes, both made exactly one publication. Candidate live state matched independent full replay and adoption. This is recovery-input coverage, not a production-floor throughput or power-loss result.

Eleven focused ordinary groups, ten ext4 race groups, seven original prune cuts and six byte-debt cuts passed, plus source map, producer identity and both Linux builds. [Receipts](checkpoint-online-prune.log) · [Cumulative patch](df124-consolidation.patch) · [Byte-exact replay](replay.log)
