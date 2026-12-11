# LR435: inspect real shard feedback with corrected prefetch counters

LR434's hosted model held the physical stream fixed and showed only that duplicate misses can shift a feedback boundary. This native follow-up keeps the engine chunk cache live across scan and recurring-read phases rather than purging for each request as MA1159 does. Compare pristine vs owner-only counting on the same packed authority history and 2/4 MiB chunk-cache caps. Log accepted insertions, evictions, hits/misses and each shard's throttle at phase boundaries, as well as exact signed bytes and ordinary CPU/allocation summaries. Teardown waits for each serving cohort before replacing caches.

This is a generated trajectory, not deployment QoS or advice to set smaller caches. If actual throttle histories do not diverge meaningfully, retain LR434 only as a synthetic boundary demonstration. If they do, separate that policy response from the already verified accounting correction.
