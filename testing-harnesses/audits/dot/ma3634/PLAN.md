# Real prune apply with a synchronous reusable frame buffer
MA3626 demonstrates bounded reuse for ordered JSON frames.
Here prove the receiving journal append consumes the frame
within the existing synchronous serial mutation; no buffer
is reused before completion. Keep FORMAT upgrade before
the first frame, parse/check/removal order and counters.
Compare exact journal bytes, normal apply and a controlled
second-sync failure + native reopen/replan on identical
v1/J2 fixture clones. This is an explicit lab alternate,
not a production default or power-loss claim.
