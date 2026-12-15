# LR919: separate durable groups from follower acknowledgment waits

[Autonomous Commit, SIGMOD 2025](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/latency.pdf)
separates acknowledging completed work from unrelated flush delay.
[DF105](https://github.com/insightlabs38-pixel/zeros3/blob/b82b981af56f90bbc8201e3eb055948b738b2ffa/testing-harnesses/deep-frontier/DF105/README.md)
already moved an idempotent miss onto one unit barrier. This study
does not change that barrier or import verification.

Exact source review: submitRootCommits takes a queue batch, processes
serial requests and contiguous root groups separately, but closes its
done channels together at the end. Cached idempotent hits avoid that
queue. The leader is still executing later requests, so merely changing
signal timing cannot let it return sooner. A follower waiting on the
first request of a multi-root submission must still wait for all of it.

Run `node model.mjs` for a synthetic trace. In one mixed schedule
(12 abstract ticks) a follower with already complete work can signal
at tick 1, a whole bulk submission at tick 6, and the run's leader
stays at tick 12. A homogeneous one-barrier batch gains nothing.
Service and commit order do not change. The deliberately split bulk
model is a safety control, not a claim all current bulk callers split.

Do not ship early signals from this model. A real signed trace needs
to prove follower wait under mixed import/native traffic, then cover
later-group panic/poison, waiters that have already returned, whole
submission boundaries and packet/cut consistency. Measure end-to-end
p95 before considering separating acknowledgment from leader work.
