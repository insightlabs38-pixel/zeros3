# DF14 · Succinct content location and identity economics

The adopted research capability is a native ordinal locator
generation. It keeps exact identity in the existing sealed-pack
index and stores a compact, checksummed reference in the advisory
sidecar. It is available through explicit flags. Existing pack,
authority, namespace and transfer formats and default lookup
behavior are preserved. The pack and ordered-dictionary alternatives
remain research prototypes.

## Native and scale results

| One-million-record panel | Persisted sidecar | Resident locator arrays |
| --- | ---: | ---: |
| Canonical packed lookup | 0 B | 56.6 MB |
| FB06 tag generation | 68.17 MB | 9.44 MB |
| Ordinal generation | 11.55 MB | 3.15 MB |
| Exact front-coded primary prototype | 42.15 MB | 0.79 MB sparse directory |

The front-coded prototype also needs the duplicate vector and a
resident input index during construction. The ordinal generation
reduced persistent overhead by 5.9× and resident locator arrays by
3.0× relative to FB06 tags. Overall retained Go heap deltas were
9.49 MB and 3.21 MB, respectively. Both compact readers opened in
approximately 12–14 ms here. The canonical open and its fully
resident exact dictionary remain a useful latency control.

At 1,048,576 unique records, warm positive p50/p95 were
0.76/1.48 µs for FB06 and 1.33/2.46 µs for ordinals.
After cache eviction, the corresponding 384-query panel was
111/133 µs versus 183/245 µs, with 1.59 versus 3.01 MB of storage
reads. Cold pages naturally warm during the panel. Noncolliding
negative queries served from resident routing without metadata I/O.
Forced equal-tag misses exercised full comparison and paid the
same two-read path. The exact front-coded prototype used one checked
block per lookup and had 4.06/5.72 µs warm positive latency, plus
block reads for ordinary negatives. Concurrent native batches
preserved exactness and measured both profiles' warm call costs.

Independent authentic measurements agree on every complete
allocation. Each profile operates on the same sealed packs.

| Native history | Canonical | FB06 tag generation | Ordinal generation |
| --- | ---: | ---: | ---: |
| caniuse ordinary CDC | 839,680 B | 847,872 B | 843,776 B |
| caniuse fine concat | 2,625,536 B | 2,924,544 B | 2,678,784 B |
| GNU Hello ordinary CDC | 2,379,776 B | 2,387,968 B | 2,383,872 B |
| GNU Hello fine concat | 5,074,944 B | 5,623,808 B | 5,169,152 B |

Where a persisted generation is wanted, complete fine-store
allocation fell by 8.4% on caniuse and 8.1% on Hello. A canonical
open adds no sidecar and has the smallest persistent footprint.
The ordinal option preserves a compact reopen path at lower disk
and memory cost than FB06. Native fine-grained warm 4 KiB medians
were 0.82–0.84 ms on caniuse and 0.86–0.98 ms on Hello for
ordinals. FB06 ranged from 0.80–1.15 and 1.03–1.34 ms. The load,
class and order-specific receipts support a trade-off, with no
general signed-latency improvement claimed.

## Construction and lifecycle

At the million-row scale, sampled build heap growth was 5.5 MB
for the ordinal builder and 63.0 MB for the existing generator.
The sorted merges used 0.64 s versus 0.41 s in the final paired
trial. The bounded shortest-run schedule reduced ordinal builder
process writes from 126.65 MB in development to 81.95 MB with the
same persisted size. Final disk writes were 70.69 MB, compared
with 68.17 MB for the native FB06 build. A smaller final sidecar
does not imply less total construction work.

Moving a sealed two-record pack across tiers invalidated the
ordinal binding for 131,073 distinct records. Exact live and
reopened lookup stayed correct through native fallback. The rebuild
wrote 8.68 MB to disk and republished a 1,445,888 B generation.
The predecessor and staging files occupied 1,445,888 and
8,679,424 B at the publish fence. The current format still
rebuilds as a unit. Stable local pack names alone cannot preserve
a table of global ordinals across arbitrary inventory changes.

The separate namespace accounting panel retained 80 visible keys
over 240 writes. The existing checkpoint and metadata-page files
used 36,864 B, the journal used 155,648 B, and the snapshot
used 24,576 B. These costs remain independent of content routing.
[Native inventory](AUDIT.md) · [Method](METHOD.md)

## Pack metadata and fine-record break-even

The shared digest-plane prototype preserved all 13,927,653 packed
payload bytes across 39,045 MDN records. The copied packs shrank
from 17,772,544 B to 16,089,088 B allocated, a 1,683,456 B
reduction. Each payload was verified through its new offset.
That architecture would change how repair recovers a missing
exact index, and it remains outside the qualified native format.
Recovering identity instead from existing headers trades the
index copy for interleaved body-header reads. The measured
header walk is retained as a separate reconstruction control.

The present 96-byte direct metadata charge, as a fraction of an
individual record including metadata, is approximately 27.3% at
256 B compressed payload, 8.6% at 1 KiB, 2.3% at 4 KiB,
0.6% at 16 KiB, and 0.15% at 64 KiB. These ratios exclude
locator, allocator, dependencies and dictionaries. A 52-byte
direct metadata layout would lower the first two ratios to
16.9% and 4.8%. The compressed payload, rather than the logical
chunk size, sets the relevant denominator.

The matched full MDN store measured 19,419,136 B canonical,
21,954,560 B with FB06 tags, and 19,845,120 B with ordinals.
Ordinals saved 2,109,440 B relative to FB06. MDN ordinary CDC
uses only 2,490,368 B.
Its 13.9 MB compressed pack payload alone remains far beyond
the CDC store. Even eliminating direct pack metadata cannot
recover the lost compression context. Locator savings and the
experimental pack savings are separate measured effects. They
cannot be combined as a qualified native representation.

## Qualification

The two native authentic runs verified 432 signed payload responses,
including 72 cache-evicted probes, and 24 signed HEAD/repeated-PUT
pairs. All targeted pages reported no residency after eviction.
Focused race coverage exercised duplicate ordering, exact equal-tag
misses, invalid ordinal and pack row fallback, interrupted generation
publication, stale tier bindings, native GC and old-generation
compatibility. A DF13 binary verified the original packs in a store
with the new sidecar. Bounded native generation fuzzing completed
7,328 cases. The single-file build passed.

## Follow-on implications

- DF15 can price an optional persisted locator near 11 B per
  primary at scale, and should retain the measured direct pack
  and allocator charges when selecting granularity.
- DF16 should test shared compression context against the
  remaining fine-grained payload expansion and charge each
  retained dictionary, reference and access path.
- DF17 or a later maintenance study can evaluate stable segment
  identities and partitioned retirement. A sparse pack move
  still requires a global ordinal generation rebuild.
- General representation research should keep immutable digest
  identities in authority and transfer. Compact local references
  are viable where their generation and translation costs are
  explicit and independently recoverable.

[Reproduction](REPRODUCE.md) · [Raw evidence](raw/)
