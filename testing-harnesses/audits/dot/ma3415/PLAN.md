# MA3415: verify the quiet-checkpoint portfolio without waiving the old bound

An optional combined patch for the already qualified multipart trigger,
the standalone post-success debt check if it passes MA3411, and the
small defensive unavailable-journal guard. MA3394 standalone remains
held: an existing bounded-suffix assertion failed and MA3402 reproduced
that failure on stock. Do not treat stock misses as passes. This combined
gate must pass the existing bound, cut, failure, close and multipart
checks unchanged, plus the new direct refusal and both independent
scheduling witnesses. No throughput or automatic adoption claim.
