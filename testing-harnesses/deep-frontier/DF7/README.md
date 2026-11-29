# DF7 exact checkpoint lineage and retention

DF7 found two different storage and access opportunities. Mixed
representations improve complete retained histories, and a detached
numeric basis can retain only the information it needs for prediction.
The latter was useful for a subset of genuine Adam data. Better payload
compression alone did not resolve the cost of carrying older
checkpoints. [Preregistration](PREREGISTRATION.md) ·
[Frozen comparison](CONFIRMATION.md) · [Reproduction](REPRODUCE.md)

## Samples and field changes

OLMo-1B supplies four genuine FP32 weight steps for development.
The independent confirmation cohorts are four BF16 SmolLM2-135M
checkpoints and FP32 Adam first moments, second moments and master
weights from one rank of the Stanford GPT-2 small x21 trajectory.
The Safetensors envelopes preserve every bit in selected original
regions. Source revisions, byte ranges, original tensor or partition
geometry and SHA-256 receipts are recorded. At most 3.15 MB per step
is sampled. The native measurements are for these envelopes on the
local service. Full checkpoints and other optimizer ranks remain
unqualified. [Source and samples](sources.tsv) ·
[Development samples](development.json) · [Confirmation samples](confirmation.json)

| Adjacent aligned median | Exponent match | Row-shifted match | Sign flips | Mantissa bit entropy with exponent unchanged |
| --- | ---: | ---: | ---: | ---: |
| OLMo weights, 1,000 steps | 70.4% | 21.5% | 3.4% | 22.74 of 23 |
| SmolLM2 weights, 240,000 steps | 28.3% | 20.6% | 26.0% | 6.99 of 7 |
| Stanford first moment, 1,000 steps | 20.7% | 16.3% | 49.3% | 23.00 of 23 |
| Stanford second moment, 1,000 steps | 67.7% | 18.6% | 0.0% | 22.94 of 23 |
| Stanford master weights, 1,000 steps | 47.6% | 20.9% | 10.2% | 22.94 of 23 |

Row shifts retain within-region marginal structure and disrupt alignment.
In OLMo the median match dropped to 40.4% at a 7,000-step interval.
The second moment had the most durable conditional signal. Its median
exponent match was 39.3% at the same interval, with a 15.5% shifted
match. First moments had almost random signs even at short intervals.
Within the sampled OLMo weight regions, horizontal and vertical coarse
residual agreement were close (49.7% and 49.6% at 1,000 steps).
Marginal bit-plane entropy describes these sampled fields. It allows
dependencies between planes or words and supplies no universal
compression bound.

## Independent numeric coders

At OLMo step 2000 the packed target payload was 1,835,008 B as raw
windows, 1,523,038 B under standalone FPE, and 1,412,285 B using
one-step native NRC. The best coarse high-prefix residual with literal
low bits used 1,529,737 B before any retained basis. XOR, modular
integer, separate float fields, row lifting and sparse positions
could not improve the matched native result. Explicit step-spacing
extrapolation took 1,432,536 B at step 3000 versus 1,403,293 B for
one-step NRC, before charging the second predecessor. At step 10000
standalone FPE beat both single- and two-anchor prediction. Exact
coarse transforms were tested on every 16-bit pattern and deterministic
32-bit patterns, including the NaN and signed-zero encodings.

The held-out BF16 whole payload again favored FPE. At step 480000 it
used 1,187,123 B versus 1,377,109 B for one-step NRC, yet a subset of
tensors still paid for real anchors in the mixed native store.
At Stanford step 2000 coarse signaling on the second moment came
within 534 B of the one-step native residual. At step 3000 the direct
NRC residual won there, using 765,764 B. First moments favored
standalone FPE. These different mechanisms explain why aggregate
file-level correlation obscures the benefit of selectively retained
source data. Full per-tensor costs are in the native receipts.

## Complete native history

The fixed small-catalog search enumerates actual CDC, archive and
native ZN7 windows with a maximum of two version hops. It charges
each immutable component once, authority metadata, a packed file
layout and allocation rounding. All selected variants are separately
materialized through native authority and packing. Finite optimality
applies to the available candidates and cost model. The model’s
metadata and compact-file assumptions differ from actual pack grouping.

The table shows allocated bytes for each four-checkpoint confirmation
history. All 145 allocated-byte receipts repeated exactly after a second
independent fetch and reversal of the lane, lineage and history order.
Archive is the allocation-priced native control. The matched
access-priced control made the same allocation choices in these cohorts.

| Sampled history and lane | Visible (B) | Snapshot (B) | Pruned (B) |
| --- | ---: | ---: | ---: |
| SmolLM2 CDC | 6,942,720 | 6,946,816 | 1,777,664 |
| SmolLM2 archive | 5,197,824 | 5,201,920 | 1,323,008 |
| SmolLM2 native ZN7 | 5,332,992 | 5,328,896 | 4,128,768 |
| SmolLM2 mixed | 4,915,200 | 4,911,104 | 2,523,136 |
| SmolLM2 detached-only search | 5,210,112 | 5,201,920 | 1,323,008 |
| Stanford CDC | 12,627,968 | 12,632,064 | 3,182,592 |
| Stanford archive | 10,559,488 | 10,563,584 | 2,658,304 |
| Stanford native ZN7 | 10,850,304 | 10,850,304 | 8,331,264 |
| Stanford mixed | 10,334,208 | 10,317,824 | 7,802,880 |
| Stanford detached-only search | 10,539,008 | 10,522,624 | 2,740,224 |

The mixed search chose one archived first checkpoint and three
first-anchor dependents on SmolLM2. The same restricted oldest policy
matched the global result on this history. On Stanford, mixed selection
beat nearest and oldest by modeled 40,960 B and 73,728 B respectively.
Its edges retained two predecessors when only the most recent version
remained. Ordinary archive was strongest after prune in both
confirmation histories. The detached-only search charged 2,711,552 B
for the Stanford survivor, close to the measured 2,740,224 B. It
selected a sign/exponent-only basis shared across the three targets,
using just the regions that earned their cost in the real native
payload screen. SmolLM2's detached-only search chose direct archive.

## Signed access and migration

The primary trace uses one signed client with replay caches and shared
reconstruction disabled. All 11,940 signed observations matched the exact
status and bytes. In the two four-version Stanford runs, the detached
lane used 68–77 ms process CPU per trace versus 441–472 ms for archive,
73–76 ms for stock ZN7 and 257–264 ms for the mixed lane. The median
run-level 4 KiB p95 was 1.65–1.75 ms for the detached lane, 20.63–21.17
ms for archive and 2.67–2.84 ms for stock ZN7. CDC used 19–21 ms CPU
and 0.33–0.34 ms sampled 4 KiB p95. The detached lane gives up 81,920 B
of post-prune allocation versus archive and stays close to stock ZN7's
CPU while carrying far less after retirement.

SmolLM2 mixed selection used 75–83 ms process CPU versus 406–458 ms
for archive. Its sampled whole maximum was 22–26 ms versus 15–17 ms
for archive. Per-request CPU and latency can favor different options
even when storage and overall CPU move together. Whole samples are
too few for population tail estimates.

The frozen panel measures independent materialization after retirement.
Converting the SmolLM2 mixed survivor from 2,523,136 B to 1,331,200 B
wrote about 3.17 MB of stage and carry data. The Stanford mixed
survivor freed 5,124,096 B after 5.85–6.29 MB of writes. Converting
the detached Stanford survivor freed only 57,344 B at a comparable
write cost and restored the slower archive read path. This charges
verified full readback and native pack placement. A planner that
assumes retirement is free could choose the same migration for all
three cases and get materially different economics.

## Native scope

Compact ZN7 is opt-in via `AuthPolicy.CompactNumericBases`. It
remaps directory references to their used version bases and preserves
auxiliary references and gap dependencies. An existing-format reader
verified the pruned store. In these cohorts an omitted direct edge
still led to an ancestor transitively, so this reduced declaration
counts without changing pack allocation. It lets the authority graph
express the actual writer dependencies without promising reclaimed
space for every unused edge.

The detached projection and proof-before-publication path are separate
native offline capabilities using the existing ZN7 format. The
refactored publisher repeated all four Stanford allocation phases
exactly. Its two visible signed traces used 73 and 90 ms process
CPU. The previous engine deep-verified the detached representation.
Wrong-anchor identity and a canceled operation were refused before
publication. Focused race tests also covered actual importance matrix
retention, ordinary ZN7, and the new native publication path. The receipts include
verified native staging, immutable dependencies and pack placement. The region gain screen,
oracle, coarse bitplane and extrapolation comparisons stay in tests.
The corpus does not justify a default checkpoint predictor or
global migration policy. Close and distant weights and different
optimizer buffers require different decisions.
