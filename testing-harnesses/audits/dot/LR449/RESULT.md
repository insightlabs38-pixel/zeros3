# LR449: extra-gap optimization has little headroom in the measured windows

Used exact aligned page windows emitted by MA1202, not its already
aggregated GET counts. The bounded oracle computes minimum transferred
bytes at each feasible GET count within the observed interval boundaries
and incumbent per-GET piece size. It matched exhaustive cuts on 400 small
random cases (1–8 intervals) and used no remote I/O.

Only two of seven bundled grouping windows had any beyond-zero-gap
frontier point by 256 KiB. A whole curl grouping window can exchange
16,384 bytes for one modeled GET; a Pingora interior window can exchange
229,376 bytes for one. The native full-gap test confirmed the Pingora
cost, while no-gap joining retained the stock bytes for every scope and
still reduced whole-stream GETs by 65–86% by median. SQLite's interior
has no profitable additional partition under the tested gap bounds.

Do not import an online DP, request budgets or latency priors from the
vector-index papers on this evidence. Their workloads have broader
scattered intervals and different concurrency constraints; see
[SOURCES](SOURCES.md). The aligned union gets most of the benefit
without a variable byte-vs-request policy. Measure first-byte and
completion under alternative delays before selecting it. This model
does not include demand racing prefetch, cache hits or link scheduling.
