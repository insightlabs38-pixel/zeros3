# MA3269: Retry sleeps can exhaust both speculative hedge slots

On the pinned DF97/98 source, a loopback origin holds one valid
speculative owner. Two unrelated alternate ranges get ordinary
retryable 503s. Synchronize their fourth responses. At the decision
for a third, healthy page, two logical slots were reserved, zero
alternate HTTP handlers were active, and each contender had
made exactly four attempts. Zero requests reached the healthy
alternate before the original was released. Without the two
contenders the exact same healthy read used one alternate and
returned before original release.

Normal and race reproduced the same counters. All three final
bodies and the no-contender control matched their checked bytes.
The hook observes denial only; it doesn't modify scheduling.
This is an idle-backoff witness on loopback, not a fleet latency
or throughput measurement.

Do not remove retries: the [transient recovery control](../ma3265/README.md)
shows where that loses. Nor does exposing both slots during sleep
alone bound retries: [LR890](../lr890/README.md) shows how it can
raise attempted requests during common failure without any wins.
Keep current policy pending actual mixed-origin and outage controls.
