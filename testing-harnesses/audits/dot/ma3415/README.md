# MA3415: verify the quiet-checkpoint portfolio without waiving the old bound

An optional combined patch for the already qualified multipart trigger,
the standalone post-success debt check if it passes MA3411, and the
small defensive unavailable-journal guard. MA3394 standalone remains
held: an existing bounded-suffix assertion failed and MA3402 reproduced
that failure on stock. Do not treat stock misses as passes. This combined
gate must pass the existing bound, cut, failure, close and multipart
checks unchanged, plus the new direct refusal and both independent
scheduling witnesses. No throughput or automatic adoption claim.

## Verified optional DF104/105 bundle
Nine ordinary and eight runtime race groups passed, including
the original bound, cut, synchronization failure and shutdown
tests without changes. The default-floor multipart witness,
busy/quiet full replay, and unavailable-journal checkpoint refusal
each passed in the combined engine. Ordinary/race accepted
9,252 valid create/abort pairs and the race suffix was 261,545 B.
Both Linux builds, the exact stamp and the inverse passed.

The bundle replaces the standalones when taking these changes
together. This does not unhold standalone MA3394 or assert an
extra checkpoint is free. No upstream branch or default changed.
