# DF4 confirmation protocol

The primary candidate is two-slot verified active replay plus bounded LRU
and range hits from an already verified output. The principal mechanism is
avoiding repeated reconstruction across disjoint requests and reducing
sparse reads on an already resident body. A sparse miss always uses the
ordinary signed range reader. No online durable transition runs in this
candidate. The fixed-tier, ordinary native path, active sharing, whole-only
LRU and two-hit arms remain comparators. The dual-price prototype remains
development evidence.

Freeze the experiment before running on the libuv and Ninja histories. Both
histories use the same native DF3 joint-read selection policy. Report the
result even when some or all of the versions use an ineligible format. Do
not change candidate generation or pick another family based on these
results. Each lane starts with an independent native store clone, dropped
filesystem pages and an empty transient cache. The crossfade, alternating,
paced and revision phases are run sequentially at 896 requests each, with
448 whole and 112 each for sparse 4 KiB and 64 KiB reads, HEAD and PUT.
Require the exact signed body or metadata and final deep store verification.
Report per-run p99 and support counts at 2, 8 and 32 clients. Treat small
tail differences and single-run reversals as uncertain.

Evaluate the service frontier using CPU, completions, p99 by request class,
sampled process heap and charged verified-body residency, alongside
maintenance completion and writes. Separate observed paced service time
from end-to-end time including dispatch delay. A policy which improves
steady reads can still lose under a distinct-key or alternating burst.
Report the conditions associated with each loss and both download/replay
runs. Rank only within matched client, trace and family arms. Run both
independent downloads without concurrent benchmark processes and reverse
lane order on the second. Keep the same cache cap in all arms for a family.
The cold initialization is repeated for every lane. No confirmation
measurement controls the policy or changes these traces.

The native size and measured migration model stays a distinct experiment.
The measurement requires separately pricing initial materialization,
finalization, dependence on profitable duration and the cost of later
reoptimization. A small service-cost advantage of direct CDC over a warm
transient copy is insufficient without physical and transition evidence.

```sh
df4=testing-harnesses/deep-frontier/DF4
bash "$df4/fetch-confirmation.sh" /tmp/zeros3-df4-confirm-a
bash "$df4/fetch-confirmation.sh" /tmp/zeros3-df4-confirm-b
GOMAXPROCS=2 go test -c -o /tmp/zeros3-df4.test .
GOMAXPROCS=2 ZEROS3_DF4_CONFIRMATION=/tmp/zeros3-df4-confirm-a \
  /tmp/zeros3-df4.test -test.v -test.run '^TestDF4Confirmation$' -test.timeout=20m \
  > df4-confirmation-a.log 2>&1
GOMAXPROCS=2 ZEROS3_DF4_CONFIRMATION=/tmp/zeros3-df4-confirm-b ZEROS3_DF4_REVERSE=1 \
  /tmp/zeros3-df4.test -test.v -test.run '^TestDF4Confirmation$' -test.timeout=20m \
  > df4-confirmation-b.log 2>&1
```
