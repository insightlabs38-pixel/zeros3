# LR892: Global first-attempt feedback misclassifies clustered failures

[LR890](../lr890/README.md) found that starting more alternates during
backoff can worsen common-origin failures. The [gRPC hedging
guide](https://grpc.io/docs/guides/request-hedging/#throttling-hedged-rpcs)
uses server-scoped feedback instead of a fixed global metering rate.
Test whether *first attempts only*, short retention, and periodic
probes can preserve healthy opportunities without counting the same
retry failure repeatedly. This is an inference tested in a discrete
model, not an implementation or benchmark of gRPC.

The table compares two stock logical slots, attempt slots with an
eight-chain cap, and the 3-of-4 / 160 ms lookback / 45 ms probe arm
over the same 512 staggered bursts. The full result covers four
adaptive parameter sets, burst and faster arrival schedules, no
errors, transient errors, and origin recovery.

| Model shape | Stock | Unmetered attempt slots | Adaptive |
| --- | ---: | ---: | ---: |
| Total outage, transport starts (no wins) | 8,209 | 28,778 | 8,704 |
| Spread failures, transport starts | 9,516 | 20,981 | 20,981 |
| Spread failures, healthy p95 (ms) | 329 | 12 | 12 |
| Clustered partial failures, healthy p95 (ms) | 313 | 12 | 301 |
| Outage clears mid-trace, healthy p95 (ms) | 277 | 244 | 268 |

Global recent outcomes cannot distinguish sustained trouble from
a cluster of failed pages mixed with healthy ranges. The same arm
that contained total-outage starts reverted most of the healthy
p95 benefit under clustered partial failure. Other parameter sets
traded outage suppression for recovery and none established a
robust default. Keep the higher-risk policy out. Actual scheduled
loopback results would still need to price short attempts made
against a shared backend queue and independent origins.

Run `python3 lr892/adaptive.py`: the extension pins LR890's
source, shares its RNG/owner/transport timing, and keeps at most
two active attempts. This includes no service queue feedback,
connection cost, actual provider observations, or production p95.
