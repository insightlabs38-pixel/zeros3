# DF4 workload shifts and foreground QoS

A bounded transient tier can amortize exact compressed-output replay
across disjoint requests. Demand shifts change which translated bodies
remain resident. Serving validated byte ranges directly from those bodies
reduces work without materializing more bodies for sparse misses.

The [DF4 preregistration](PREREGISTRATION.md) used evidence from DF2-SATURATION
(active replay overlap) and DF3 (actual heterogeneous placement and costly
retention transitions). The [development report](DEVELOPMENT.md) preserves
policy variants, early results, and the native service and migration ablations.

## Independent native service evidence

The [frozen experiment](CONFIRMATION.md) used four authentic releases each
for libuv and Ninja, with fresh independent downloads and reversed lane
ordering. DF3 selected three relative DEFLATE translation targets in
libuv and two in Ninja. Other versions reached their usual readers.
Across both repeats there were 258,048 signed requests without a recorded
mismatch, timeout or other failure, with 288 complete phase receipts.
Each phase had 448 whole reads and 112 of each other class. The 72 crossfade
maintenance operations completed successfully and wrote one pack each,
with 301,248 B written in each run.

The table gives medians of the paired ratios of the range-enabled prototype
to whole-only LRU over 24 matched phases per family, with six paced pairs.
Both arms retain transient whole outputs and use existing active sharing.

| Family | Process CPU | Whole p99 | 4 KiB p99 | 64 KiB p99 | HEAD p99 | PUT p99 | Paced offered whole p99 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| libuv | 0.65 | 0.96 | 0.72 | 0.58 | 0.67 | 0.80 | 0.50 |
| Ninja | 0.36 | 0.65 | 0.19 | 0.31 | 0.49 | 0.62 | 0.39 |

The range prototype reduced CPU in 23 of 24 libuv pairs and 24 of 24 Ninja
pairs. Against active sharing alone, the median CPU ratios were 0.24 and
0.22. Whole p99 also fell in all 48 sharing-only comparisons. Individual
classes can lose. The first libuv alternating phase at 8 clients had a
4 KiB p99 of 28.76 ms with range reuse and 22.40 ms with whole-only LRU.
In the second libuv crossfade at two clients, PUT p99 was 16.26 versus
3.61 ms. Tail ratios reflect finite samples and the two-core shared-service
environment. Offered latency includes scheduled dispatch backlog, and the
raw records also keep the post-dispatch and first-byte samples.

The largest charged cache residency was 1,351,680 B for libuv within a
2 MiB cap, and 294,912 B for Ninja within a 384 KiB cap. The prototype
also charged active replay buffers against the shared producer limit.
CPU, allocated bytes, heap samples, GC cycles, exact response counts and
maintenance timing remain available in the raw evidence.

## Why these choices work

Active sharing removes concurrent duplicate work only. LRU adds reuse
across separate requests. At 32 clients in the development distinct-key
phase, the LRU arm without active sharing queued long enough for whole
p99 to reach 2.03 s. With sharing it reached 119 ms. Reusing verified
whole bytes for ranges addresses a separate source of repeated CPU.
A range miss retains the DF1 reader's normal access cost and does not
trigger a full replay. This matters on the changing working set.

Fixed hot-key caching loses when popularity shifts to another version.
Conservative two-hit and replay-price admission sometimes reduce eviction
costs. The replay-price prototype's elapsed work estimates are sensitive
to concurrent service, and the development runs did not establish a
consistent frontier advantage over simpler choices. The complete
receipts retain the comparisons. These findings leave global workload
prediction and cross-object fairness outside the verified regime.

## Durable transition evidence

On a libevent target, warm transient reuse spent 0.80 ms process CPU per
signed whole read. Native direct CDC spent 0.75 ms, and compact native
replay spent 21.26 ms in the same experiment. Keeping the compact plan
required 1,241,088 B of store allocation, including the retained snapshot.
Direct CDC required 1,855,488 B. The transient tier held 720,896 B in
RAM. Direct conversion wrote 2,572,288 B across publication and
finalization. Candidate generation, publication and physical finalization
for the reverse wrote 20,234,240 B. Reopening and verifying the store
showed the same exact signed identities through both conversions.

In the pricing model the cost of a move includes CPU and actual writes,
with sampled storage and memory rents varied independently. The measured
forward transition alone can repay quickly in CPU when comparing direct
with uncached compact replay. Treating that as a cheap reversible move
omits the much higher measured cost of rebuilding the compact plan. A
warm transient copy narrows the CPU gap to about 0.05 ms per read.
The relative value of CPU, RAM retention, space and writes changes what
wins. These results support a bounded transient response to repetition
and an explicit offline decision for persistent placement.

A second native test used the same four-release libevent history, retained
a snapshot, and then removed that snapshot and pruned to one current
survivor. It compared instant materialization plus full finalization,
instant materialization with delayed finalization, waiting to materialize
until expiry, and keeping the compact plan. Each phase verified the real
store, reachable snapshots and the signed survivor after reopening.

| Policy | Snapshot-retained allocation (B) | Pruned allocation (B) | Measured conversion and finalization writes (B) |
| --- | ---: | ---: | ---: |
| Finalize each time | 1,855,488 | 749,568 | 3,280,896 |
| Materialize now, defer finalization | 1,974,272 | 753,664 | 1,462,272 |
| Wait for expiry | 1,241,088 | 753,664 | 1,462,272 |
| Keep compact | 1,241,088 | 847,872 | 819,200 |

Delaying finalization saved 1,818,624 B of writes, with 4,096 B more
allocated at the pruned direct endpoint. Waiting for expiry also avoided
the intermediate extra footprint, at the cost of retaining compact-read
latency until the change. The totals price conversion and maintenance
passes. Snapshot publication, deletion and pruning journal writes are
outside those counters. Tighter candidate controls or a high expected
next-epoch benefit can justify an offline change. The tested online policy
does not initiate representation migration.

## Engine capability and qualification

A service can explicitly enable the native verified replay tier during
server setup with a byte budget. It associates every cached body or flight
with the authorized bucket, key, journal-backed manifest identity and
current representation root. Verification and recovery advance a generation at the existing
read-cache purge sites. A pre-invalidation flight cannot
populate the newer generation. Independent pins retain their byte charge
until delivery ends. Entries are capped at 128, producers at two and
concurrent lease holders at 64 per flight. The scheduler refuses excess waiting leases
and the tier uses the ordinary reader for that work. Body verification
uses the existing size-bounded decoder, exact length and SHA-256.
The native capability is in `zeros3.go` and uses the normal signed serving
path. The rent and conservative-admission experiments remain test drivers.

The scope is eligible DEFLATE translation. The experiment does not establish
tails for larger bodies, many independent tenants, cross-host transport,
cache-disabled repair reads or online representation migration. Cold whole
readers may still queue behind unrelated admitted replays. Native store
diagnostics inspect the real records. An already verified body may serve
while resident until the normal read cache is invalidated.

The native qualification ran the frozen range prototype and the callable
tier at 8 and 32 clients on both histories. All 28,672 signed requests
passed, as did all eight maintenance phases. The median paired native to
prototype CPU ratio was 1.07 on libuv and 1.01 on Ninja. Whole p99 ratios
were 1.16 and 0.96 respectively. The qualification preserves that measured
libuv cost while demonstrating the range tier still runs on the same
verified service and workload contract. These were additional matched
qualification arms on the known files. The blind confirmation is the
two earlier complete panels.

The focused race run passed and the single-file build succeeded. The
signed tests cover bounded pins, oversized admission, namespace revision
scope, unauthorized requests, Verify invalidation, a missing replay
constituent, peer repair and exact reads after repair. All four selected
authority-revert interruption cuts recovered acknowledged bytes and
completed idempotently. The research contribution is the callable transient
tier and a measured reason to defer persistent placement changes when an
equivalent warm tier is available. Future qualification needs broader
workload sizes, pressure across tenants, cold contention and open-ended
service operation.
