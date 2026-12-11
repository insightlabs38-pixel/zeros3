# MA1267: exact known-body replay through the normal retry loop

**Outcome: one more experimental lifetime gate passed; no engine port.**
The existing request loop supplied the normal credential check,
semaphore, retry/backoff and status handling. A local fixture test
transport consumed and verified the first authorized payload, then
returned an ordinary synthetic 503. The second request reached the
normal signed loopback endpoint and published exactly the same 5 MiB
test body in both buffered and bounded-body controls.

Both arms counted one retry, two PUT attempts, no final failures,
and exact signed HEAD/full digest. The bounded body made two fresh
cursors and drained each before proceeding. This validates one
ordinary post-body transient scenario with a test-injected attempt
factory. It is not an external error injection run, full protocol
coverage, redirect proof, or claim that permanently blocked native
reads can be reclaimed.
