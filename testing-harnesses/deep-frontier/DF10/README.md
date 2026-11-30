# DF10 exact archive replay

DF10 improves exact native archive access at the existing stored
bytes. The opt-in `ZEROS3_ARCHIVE_BUCKET_REPLAY=1` enables
chronological predictor buckets, reuse of predicted-header tokens,
and tighter sparse plaintext reads. The existing whole-object
sequential schedule is an independent control. [Protocol](PREREGISTRATION.md) ·
[Prior implementation and literature](AUDIT.md) · [Evidence](results/)

## Why archive was the principal target

On signed whole access, incumbent candidate search including
insertion and common-prefix comparison accounted for 75.8% of
sampled CPU on Lua, 75.6% on curl and 84.8% on libiconv. Sparse
libiconv still spent 65.0% there. The predictor regenerates ranked
LZ decisions from authenticated semantic plaintext for the saved
range-coded contexts. Existing authenticated unit seek offsets
already avoid replaying the entire prefix. The work inside those
units and repeated predicted-block work are the larger archived
costs. [Incumbent sampling](results/incumbent-pprof.txt)

The separate translation experiments confirmed that entropy decode,
output, frame assembly, SHA-256 and CAS all contributed to DF1
cost. Bounded word refills reduced CPU modestly. A 512-entry
literal transducer produced one or two target literal fields per
entry for valid uncorrected prefixes, with at most eight tables
allocated per frame. Its additional savings were small and
range tails did not improve consistently. The best tested mixed
relative results were roughly 5–9% below the incumbent CPU across
Lua, curl and nginx. Those experiments stay at `f74e2a6`.
GF7 frame SHA still requires producing the whole touched frame.
The ability to reproduce a partial byte interval does not itself
authenticate that interval. [Translation ablations](results/translation.log.gz)

## Exact indexed archive mechanism

For a profile that inserts every position, the old hash bucket
chain is exactly the earlier positions with the same hash, ordered
from newest to oldest. Count and reverse-scatter positions into
contiguous chronological buckets, retaining one inverse index for
each plaintext position. Query immediately before the current
position, in reverse. The original chain length, 32 KiB lookback,
match limits, frontier, tie behavior, adaptive contexts and work
charges therefore encounter the same candidates in the same order.
Emulated and interior-skipping profiles continue through their
stateful matchers.

Index construction takes linear work in the bounded plaintext
span plus 65,536 bucket slots. A query examines at most the
incumbent chain limit, up to 256 candidates and 258 bytes per
candidate. The extra position and inverse arrays use 8 B per
indexed position plus 256 KiB of bucket offsets. A maximum
1 MiB unit with a 32 KiB warm span can require about 8.5 MiB
of extra indexing storage in a worker. The pool only retains
arrays through 256 Ki positions. Each operation derives this
state from verified plaintext. No persisted index is added.

When a predicted header requires the whole block's tokens, the
indexed reader emits from that already-built token buffer. This
preserves block syntax, phase and exact output and removes reads
that would revisit units outside the existing eight-unit cache.
For sparse ranges through 64 KiB, plaintext fetches follow
the extents requested by predictor units and lookbehind. Existing
plaintext buffers can still reuse overlapping checked bytes. The
whole sequential route keeps its existing CRC and object hash.
Seek replay keeps the existing authenticated-input and admission
proof contract.

The exact-prefix map experiment used old hash-bucket ordinals
and a conservative skipped-work bound. It lost to the incumbent
on every development history. Reusing one larger chronological
index across units also failed to consistently beat unit-local
builds. In libiconv, combined indexed CPU fell from 4.93–4.95 s
to 2.02–2.06 s per whole request. Optimized sequential used
1.94–1.99 s compared with 2.88–2.96 s for incumbent sequential.
On 4 KiB reads mean logical plaintext fell from 568 kB to
393 kB. The independently measured result below uses the final
bounded implementation. [Combined measurements](results/combined-native.log.gz)

The retained libiconv whole profile spent 12.05 sampled CPU
seconds across six requests, compared with 28.67 in the incumbent
profile. Contiguous candidate evaluation still accounted for
64.7% of optimized samples, and rebuilding each unit's bucket
index accounted for 11.7%. The remaining CPU costs
are in candidate scoring and authenticated block geometry. Native
seek-index preparation for the isolated confirmation geometries
took 29–254 microseconds, distinct from per-unit reconstruction.
[Optimized sample](results/optimized-pprof.txt)

## Above the GF7 cap

The 10,950,833 B GNU Bash release exceeds the unchanged GF7
compiler limit. The existing native streaming DEFLATE parser
and bit writer independently re-emitted its exact gzip SHA-256
using a 32 KiB history window and at most one stored block's
payload scratch. This parsed 435 blocks and 6,773,953 tokens.
It proves the streaming substrate can traverse this object.
Segment-local GF7 candidate discovery, cross-segment metadata and
separate output proof remain future work.

## Independent native confirmation

Two acquisitions and reversed arm orders verified 1,536 signed
requests. All 192 cold samples started after mincore recorded zero
resident data pages, before reopening normal metadata. Exact root
IDs and visible allocated bytes reproduced. Each comparison used
the same store across modes. CRAN maps retained 2,449,408 B and
GNU Readline retained 3,874,816 B. Both older-reader verifications
passed in each order. [Frozen protocol](CONFIRMATION.md) ·
[Pooled receipts](results/confirmation-summary.tsv)

| History | Warm whole indexed legacy CPU | Warm whole sequential legacy CPU | Warm whole optimized sequential CPU | Faster incumbent to optimized |
| --- | ---: | ---: | ---: | ---: |
| maps | 1,158 ms | 765 ms | 579 ms | 24.4% less CPU |
| Readline | 645 ms | 611 ms | 503 ms | 17.6% less CPU |

The optimized sequential route also improved warm whole completion
p50 from 410 to 319 ms on maps and 334 to 272 ms on Readline.
Readline's optimized indexed p50 was 270 ms, with higher CPU
and later first byte than optimized sequential. At four clients
across distinct releases, indexed mixed throughput went from
9.7 to 17.0 requests/s on maps and 19.0 to 24.4 on Readline.
The raw receipts distinguish first byte, completion and request
size rather than pooling their latency samples.

| History and warm range | Legacy completion p50/p95 | Optimized completion p50/p95 |
| --- | ---: | ---: |
| maps, 4 KiB | 30.39 / 75.65 ms | 20.21 / 47.87 ms |
| maps, 64 KiB | 59.60 / 127.54 ms | 39.64 / 78.81 ms |
| Readline, 4 KiB | 9.33 / 26.87 ms | 7.90 / 17.96 ms |
| Readline, 64 KiB | 22.66 / 46.69 ms | 18.23 / 34.26 ms |

Mean warm 4 KiB plaintext fell from 459 to 317 kB on maps and
360 to 253 kB on Readline. Mean process cold 4 KiB disk reads
fell from 681 to 607 kB and from 2.03 to 1.54 MB. The cold
64 KiB disk byte gap was smaller despite reduced logical
plaintext. Whole cold disk reads stayed at roughly 2.31 and
3.75 MB for the two respective families. The physical ordering
and existing pack batching stayed in place. Verified record
observations include those read through grouped prefetch. They
cover representation records, while process I/O also includes
the authority and semantic-body paths.

The maps indexed whole first-byte p50 rose from 46.4 to 47.7 ms
in the warm comparison, and cold first-byte p95 rose from
72.3 to 77.7 ms. Readline’s cold 4 KiB tail improved in the
synchronized repeats after rising in the initial comparison.
The measured cold tails remain sensitive at these sample sizes.
The indexing arrays increased sampled whole sequential live heap
from 39.5 to 53.1 MB on maps and from 52.2 to 62.3 MB on
Readline. Four-client mixed peak live heap rose 14–16 MB. Warm
whole sequential cumulative allocations grew from 43.2 to 49.2 MB
per maps request and from 61.1 to 68.4 MB on Readline. Process
RSS and heap baselines are recorded separately so the test's
prior allocation history can be distinguished from new scratch.

## Explicit header development probe

A separate prototype used the format's existing option to store
exact original Huffman headers instead of predicting them. It
left the units and the semantic body unchanged, proved the new
authority against the original wire, and repacked and reopened it.
This removes the need to reconstruct unrelated tokens solely to
tally the touched block's header.

| History | Added allocated bytes | Warm 4 KiB median, predicted to explicit | Mean units per 4 KiB request |
| --- | ---: | ---: | ---: |
| Lua | 0 | 17.75 to 6.43 ms | 9.54 to 1.42 |
| libiconv | 12,288 | 27.68 to 7.42 ms | 12.17 to 1.62 |

Lua's description grew 809 B and its packed allocation rounded
to the same total. Libiconv's description grew 12,047 B and the
visible history grew 0.18%. Its 4 KiB CPU fell from 31.32 to
8.35 ms using the same optimized reader. This probe used one
publication order on known development histories. It remains
an isolated test. [Probe receipts](results/explicit-headers.log.gz)

Focused tests preserve candidate ordering and work charges
across all thirteen profiles, including ring expiry and lazy
lookahead. Malformed-unit differentials ran 7,776 fuzz cases.
The fault test covered missing and damaged records, export/import,
repair discovery, cancellation, and exact output after reopening.
Synchronized signed service race and single-file build passed.
[Qualification](results/qualification.log.gz) ·
[Signed race qualification](results/race-synchronized.log.gz)

## Decision and next review

Keep the native format-preserving archive path opt-in. Its
benefit applies to an important storage representation with
multiple independent input shapes. Results support lower CPU
and faster completion on both held-out histories, with a live
memory premium and individual first-byte and tail regressions.
They do not establish a general 2× gain against the fastest
incumbent archive schedule. CDC remains the direct-access
reference when its larger storage is acceptable.

For DF11, price context reconstruction and access initialization
alongside residual entropy. The existing archive already stores
context-dependent compact residuals, and the native cost of
reconstructing their LZ candidate ranks remains important.
Conditional coding is still a plausible research direction where
it reduces complete bytes using cheaply available contexts.
The explicit-header probe supplies a matched storage/access
control for future consideration of restart and coding choices.
