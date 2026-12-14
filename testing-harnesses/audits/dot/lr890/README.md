# LR890: Separating a hedge's retry lifetime from active upstream I/O

[Hu et al., NSDI 2026](https://www.usenix.org/system/files/nsdi26-hu-chaolei.pdf),
§4.1, protect steady block segments with a separately available short
burst allowance; uniformly clamping throughput hurt utilization.
[Keren et al., NSDI 2026](https://www.usenix.org/system/files/nsdi26-keren.pdf)
distinguish ordinary cache misses from arrivals that are already
waiting for a pending fill. Group those arrivals first, rather than
treating 16 logical clients as 16 independent transport candidates.
[gRPC's hedging guide](https://grpc.io/docs/guides/request-hedging/)
adds failure-sensitive throttling on top of in-flight limits. These
systems motivate the distinction; their measured results don't
transfer directly to ZeroS3.

DF98 currently keeps the two hedge slots through the five permitted
attempts, including jittered sleeps. Each actual S3 request acquires
the general transport semaphore separately. MA3265 already found that
blindly dropping all retries loses transient successes. This model
instead considers two active alternate attempts and eight logical
chains, with no extra waiting queue for new contenders. Compare that
against two chain slots, plus two separate rate controls: charge every
attempt, or only retries. A finish by the original cancels an active
alternate or sleeper. Original finish times are exogenous, so the
outage experiment counts traffic without estimating queueing impact.

| Synthetic staggered case | Stock | Attempt slots | Meter all | Meter retries |
| --- | ---: | ---: | ---: | ---: |
| Local persistent failures, healthy-range p95 (ms) | 329 | 12 | 324 | 12 |
| Same mix, alternate starts / 1,024 bursts | 19,122 | 41,949 | 15,616 | 39,403 |
| Complete outage, starts (no wins in any policy) | 16,479 | 57,649 | 17,171 | 40,959 |
| No errors, healthy-range p95 (ms) | 12 | 12 | 319 | 12 |

The broad rate cap kept starts near stock during global outage but
also discarded ordinary healthy first hedges. The retry-only cap
preserved healthy coverage and ordinary transient recoveries but didn't
contain global-outage starts. Keeping concurrency fixed is not the same
as keeping transport turnover fixed. No policy is selected. Test
failure-domain estimation and actual origin-attempt counters before
changing production admission. Use actual received bytes separately
from requested ranges: a 503 often has zero useful body bytes.
ZeroS3's logical hedge-page and completed GET counters don't count
each attempted response body.

Reproduce with `python3 lr890/retry_model.py`. All 48 cells share
seeded draws per trial, 24 eligible distinct ranges, 16 KiB each,
two active attempts and equal-jitter owner parameters. This omits
pre-eligibility repricing, real queues, same-page cohort sharing
(which is isolated in LR889), and connection reuse. It makes no
actual p95, QPS, bandwidth, cost, or provider claim.
