# MA3254: Explicit cancellation bound on the exact combined engine

The MA3251 focused matrix contains cut, reopen, format and
real-pack checks, but its first source assembly did not include
the separate MA3231 signed-contention test file. Do not count
the unmatched cancellation name in its regex as a passing test.
Run that exact test normally and under race against the same
MA3251 producer blob. Verify both cancellation width receipts
and preserve the existing passed core lanes without re-running
them. There is no new engine edit.
