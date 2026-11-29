# DF4 development evidence

## Mixed service

The first 896-request expansion completed all arms at 1, 2, 8 and 32
clients, with 448 whole reads plus 112 per other class in each phase.
It balanced distinct-phase request classes across keys. The current driver
adds paced arrivals, bounded HTTP error receipts, verified streaming client
digests, time to first byte and sampled live heap. Compare within a receipt.
The earlier expansion used buffered client verification and lacked these
additions. Compiler activity overlapped some early one-client measurements.
The expanded evidence is exploratory.

| 32 clients, distinct plus maintenance | CPU (s) | Whole p99 (ms) | 4 KiB p99 (ms) | PUT p99 (ms) |
| --- | ---: | ---: | ---: | ---: |
| ordinary | 8.39 | 407.4 | 300.3 | 347.6 |
| active sharing | 2.67 | 151.6 | 60.7 | 78.0 |
| LRU with active sharing | 2.32 | 119.0 | 91.2 | 90.2 |
| two-hit with active sharing | 2.26 | 110.7 | 86.2 | 69.1 |
| replay-price with active sharing | 2.21 | 120.8 | 70.4 | 80.4 |
| LRU without active sharing | 6.40 | 2034.8 | 55.6 | 57.9 |

This trace exposes a queueing cost at the two-producer limit without active
sharing. The whole-read improvement for merged LRU comes with worse 4 KiB
and PUT tails than sharing alone. A conditional range-hit arm can reuse a
verified body without reconstructing a full body for sparse misses. The
experimental hook runs after signed authentication, namespace resolution,
preconditions and validation of the range. The focused test verifies native
fallback on a miss, endpoints and suffixes, and a signed read after revision
replacement. Pinned readers continue to consume their cache budget.

## Durable changes

The native DF3 libevent plan retained three compiled relative GF7 targets.
With a snapshot retained, version 1 was reverted to its native CDC
representation, finalized, checked, reoptimized through DF3 and verified
again after reopening. Each read arm delivered 256 signed full bodies at
one client. CPU includes the local signed client and server.

| Configuration | Allocated store bytes | CPU per read (ms) | Whole p99 (ms) |
| --- | ---: | ---: | ---: |
| compact | 1,241,088 | 21.26 | 31.90 |
| warm transient copy | 1,241,088 | 0.80 | 1.87 |
| native direct CDC | 1,855,488 | 0.75 | 0.96 |

The transient copy charged 720,896 B. Direct conversion wrote 749,568 B
during authority publication and 1,822,720 B while finalizing physical
placement. The reverse wrote 19,025,920 B during candidate generation and
publication, and 1,208,320 B during physical finalization. The two directions
used 83 ms and 6.43 s of process CPU respectively. The migration experiment
uses a disposable store through existing offline APIs. The proc I/O totals
include native pack and journal writes. Repack's logical accounting remains
in the receipt. Candidate generation and search times are separate.

The screening model charges measured service CPU and transition costs, with
separate hypothetical memory, storage and write-byte prices. The hindsight
bound permits a move before the next load observation. Online trials observe
one epoch before making a move. The oracle is checked against exhaustive
enumeration on a small trace. The model prices leaving the last decision in
force because the online policy cannot see the trace ending. This calculation
supplies hypotheses about residency and migration thresholds. Physical
evidence is one target with a snapshot, plus DF3's separate retention
economics. Demand, price and additional representations remain to be tested.

The focused range ablation completed at 8 and 32 clients. With 8 clients,
verified range hits reduced stable mixed CPU from 1.17 to 0.46 s and 4 KiB
p99 from 17.5 to 5.1 ms versus whole-only LRU. During the paced phase the
offered whole p99, inclusive of client-side backlog, fell from 196.9 to
55.8 ms. Whole response p99 after dispatch was 27.6 and 28.7 ms. The
32-client distinct phase remained a trade-off. Range reuse used 2.17 s
of CPU versus 2.13 s and its whole p99 was 107.0 versus 91.8 ms.
The native candidate remains scoped to existing reachable translated
targets. Use the registered independent drives to quantify that limit.
