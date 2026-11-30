# DF9 global page-aware detached DEFLATE selection

DF9 measures what complete shared-page accounting buys for DF8's
exact compressed output. The implementation keeps the oldest-basis
matcher, wire format, bounds, and reader. Each cell size is a
separate binary catalog. [Protocol](PREREGISTRATION.md) ·
[Confirmation freeze](CONFIRMATION.md) · [Reproduce](REPRODUCE.md)

## What the cut optimizes

Every detached frame has one fixed trial packet and a set of fixed
page records. Choosing it pays its packet, every required page, and
optionally estimated per-root locator and per-frame header charges.
The same immutable packet or page is paid once. A raw fallback
record pays once while any frame needs it. An avoided-raw rebate
implies switching all frames that use that raw record. Each rebate
node connects to the union of the required positive charges.
The residual-side cut returns the exact additive minimum over this
catalog. The exhaustive test includes shared records across versions,
zero and negative savings, duplicate pages, and overlapping uses.

Trial packets use the root's full page address space. Materialization
rebases addresses over the chosen pages and serializes the native
recipe. Hash arrays, JSON compression, repeated components,
placement and filesystem block rounding make this a different
physical cost problem. The modeled page-free, page-inclusive and
metadata-inclusive prices omit different costs. A supplemental
relaxation prices fixed independent raw and page records with free
detached packets. These bounds apply to specified catalogs and
price models. Native allocated file blocks determine the comparison.

All visible roots are also snapshot-pinned in the registered
lifecycle, so the visible and snapshot cuts have the same graph.
They can have different native allocation after name retirement
and placement. The survivor cut uses only the last root. Its
independent store applies that target choice from the beginning,
so its visible premium records what choosing early costs. An
extra control leaves a raw-only target on native CDC. Both
publication and full-lifecycle receipts account for real I/O.

## Development evidence

| Three releases | Visible (B) | Snapshot (B) | Pruned (B) |
| --- | ---: | ---: | ---: |
| libsamplerate, CDC | 11,804,672 | 11,808,768 | 3,989,504 |
| libsamplerate, archive | 4,399,104 | 4,403,200 | 4,321,280 |
| libsamplerate, DF3 mixed | 4,141,056 | 4,145,152 | 4,067,328 |
| libsamplerate, detached 1,024 | 4,349,952 | 4,345,856 | 4,173,824 |
| libsamplerate, detached 4,096 | 4,317,184 | 4,313,088 | 4,161,536 |
| tzdata, CDC | 1,384,448 | 1,388,544 | 487,424 |
| tzdata, archive | 614,400 | 618,496 | 573,440 |
| tzdata, DF3 mixed | 819,200 | 823,296 | 692,224 |
| tzdata, detached 1,024 | 839,680 | 839,680 | 692,224 |

The traced repeat matched all 180 common allocation comparisons.
The local,
page-inclusive and metadata-inclusive selectors made identical visible
choices at every size on both development families. At 1,024,
libsamplerate admitted all 216 frames and 6,713,764 of its 6,743,092
decisions were potentially shared. The page-free optimized private
subtotal was 146,580 B. Paying for the fixed pages raised it to
4,174,285 B. The exact latest-only cut chose no detached frames at
any size. Its raw-frame recipe cost 4,005,888 B after retirement
and CDC cost 3,989,504 B.

For tzdata, 32 of 33 frames offered a detached choice at 1,024
and 730,164 of 803,352 decisions were potentially shared. The
page-free minimum was 334,467 B and fixed-page minimum was
779,776 B, already above the complete native archive. The last
target likewise selected only raw frames, with a 495,616 B
raw-frame store and a 487,424 B CDC store. Larger cells slightly
reduced private packet size on libsamplerate but did not remove
the already-needed physical page union.

## Independent GNU libiconv results

The physical allocations below are from the forward acquisition and
comparison. Complete baseline, phase and signed receipts are in
[results](results/).

| Three releases or retention policy | Visible (B) | Snapshot (B) | Pruned (B) |
| --- | ---: | ---: | ---: |
| CDC | 15,388,672 | 15,392,768 | 5,439,488 |
| Archive, both price profiles | 6,742,016 | 6,746,112 | 6,414,336 |
| GF2 | 19,251,200 | 19,234,816 | 9,826,304 |
| Dense GF7, adjacent | 12,877,824 | 12,869,632 | 6,422,528 |
| Relative GF7, adjacent | 12,599,296 | 12,595,200 | 6,262,784 |
| Relative GF7, oldest | 8,179,712 | 8,175,616 | 6,709,248 |
| DF3 mixed | 8,171,520 | 8,175,616 | 6,709,248 |
| Page-aware detached, 256 | 8,822,784 | 8,806,400 | 6,365,184 |
| Page-aware detached, 512 | 8,683,520 | 8,663,040 | 6,438,912 |
| Page-aware detached, 1,024, also DF8 | 8,609,792 | 8,597,504 | 6,524,928 |
| Page-aware detached, 2,048 | 8,572,928 | 8,556,544 | 6,664,192 |
| Page-aware detached, 4,096 | 8,540,160 | 8,523,776 | 6,782,976 |
| Raw-frame recipe only | 15,278,080 | 15,249,408 | 5,357,568 |
| Survivor objective at 1,024 | 12,103,680 | 12,087,296 | 5,357,568 |
| Survivor objective at 1,024, CDC fallback | 12,181,504 | 12,177,408 | 5,443,584 |

The page-only cut matched local selection at every size. Adding root
and frame prices dropped a single translated frame at three sizes
without removing an activated page or changing the forward physical
allocation. Per-frame savings alone therefore overstated the
opportunity. At 1,024, 407 of 426 frames were compiler-eligible and
could match 9,303,514 of 10,621,167 decisions. The page-free minimum
was 3,456,536 B, the fixed-page minimum was 8,319,629 B, and the
metadata-priced minimum was 8,432,777 B. Actual allocation was
8,609,792 B. The 301 pages carried 5,337,154 logical bytes and cost
4,863,093 B with independent pack entries. The native index used
187,203 B of compressed recipes and 46,736 B of other root wire.
The placed packs had 38,220 B of indexes, 32,340 B of record headers,
880 B of envelopes, and 16,727 B of block rounding.

Using 4,096 decisions instead of the DF8 1,024 saved 69,632 B of
visible storage (0.81%, marginal) while adding 258,048 B after
pruning. The 256-decision lane illustrates the opposite retention
trade-off by carrying fewer pages and larger private programs.
The separate survivor cut chose no detached frame at any size.
Raw-frame materialization produced 81,920 B less retained storage
than CDC (1.51%, marginal), with no source pages and roughly
3.49 MB higher visible allocation than the 1,024 full-history cut.
The all-raw control achieved the same pruned allocation. This
result belongs to raw-frame packing under final single-target
retention.

The reversed run matched all 120 scientific lane/state receipts
after resolving identical-mask aliases (84 independently materialized
state receipts per order). Each order verified 1,974
signed requests. Both orders had zero resident data-file pages
immediately after all 126 cold evictions, before opening the store
and loading its normal pack metadata.

### Signed reads

Pooled libiconv latest-target p50/p95 in milliseconds. Cold uses two
matched probes per request size. Warm uses the reversed second
round from both runs. The small cold sample describes the measured
condition.

| Visible-history lane | Cold 4 KiB | Warm 4 KiB | Cold 64 KiB | Warm 64 KiB | Cold whole | Warm whole |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| CDC | 1.16/1.60 | 0.27/0.41 | 0.93/1.08 | 0.30/2.77 | 20.85/40.12 | 12.02/26.41 |
| Archive | 68.79/91.66 | 31.63/44.14 | 154.03/164.68 | 70.89/155.83 | 2594/2608 | 2496/2695 |
| Native DF8 | 10.05/10.08 | 1.66/2.72 | 14.97/15.53 | 3.81/5.37 | 173.18/197.29 | 160.43/171.17 |
| Page-aware, 1,024 | 8.87/9.10 | 1.96/2.67 | 13.40/14.23 | 3.60/5.03 | 166.55/174.73 | 152.73/173.72 |
| Survivor choice, 1,024 | 2.11/2.45 | 0.34/0.53 | 1.97/2.46 | 0.49/0.96 | 37.66/38.53 | 26.39/34.02 |

The 1,024 full-history masks agree, and the small differences
between the native DF8 and optimizer rows do not establish an
algorithmic latency gain. The raw survivor does less replay
work. Its warm process CPU was 193–207 ms per 22-request round.
Compared on the full-history lanes, CDC used 98–135 ms, the
detached lanes about 1.00–1.12 s, and archive 29.28–30.38 s.

The libiconv 1,024 catalog and model used about one second of
process CPU and a 246–258 MB sampled live heap across the two
orders. In the forward representative, encoding and profiling its
three selected roots used 0.493 s CPU, staging used 0.418 s, and
closure and content proof used 0.508 s. Staging wrote 11.68 MB
according to process I/O counters. The materialized receipts
separate CPU, allocation, stage and placement costs. Custom
lanes retain catalog data during the full sweep. Their absolute
sampled request heap includes that live compile state.

An isolated heap control released the compiler state, reopened,
and ran a garbage collection before the request sequence. Sampled
second-round peaks were 58.5 MB for DF8 and 64.6 MB for the cut.
They started at 47.7 and 54.7 MB respectively. Cumulative request
allocations were 451.6 and 451.2 MB, so this control attributes
the large full-sweep absolute heap gap to the live compiler.

The benchmark host ran Go 1.27.0 on Linux amd64 with
`GOMAXPROCS=2`, a two-CPU quota and 4 KiB overlayfs allocation units.

The exact native frame profiler counted one frame and five unique
source pages for the isolated libiconv 4 KiB span, two frames and
33 pages for 64 KiB, and 151 frames and 289 pages for the whole
target. The raw survivor used the same frame counts and zero
source pages. These are replay requirements for the measured span
geometry. The signed pack callback sees individual fetches such
as the root and can omit members loaded through batched paths.

## Physical cap and structural result

The inherited 32 KiB logical directory budget allowed 33,911 and
33,877 B serialized pages on the two coarse libsamplerate layouts.
The DF9 arms now enforce both the directory budget and the
32 KiB byte ceiling. The capped 2,048 arm used 4,325,376 B visible,
4,325,376 B snapshot and 4,165,632 B pruned. The 4,096 row in the
development table reproduced exactly under the cap. The audit found
byte-identical page lists at all five sizes on independent libiconv
and tzdata, and at the other three libsamplerate sizes. The DF8
incumbent retains its original layout.

At 1,024 the native frame diagnostics used 99.87% of carried coded
page bits on libsamplerate, 99.86% on tzdata and 99.87% on libiconv.
The dominant carried pages encoded genuinely used decisions.
Within the fixed additive model, making detached packets free
still leaves 4,027,705 B, 451,911 B and 5,785,144 B of fixed raw
and page records respectively, before root and layout costs.
This artificial bound remains below the corresponding best measured
stores. The fixed real packet and page minimum, together with
native materialization, explains why deleting the available frame
choices did not close the gap.

The global selector stays in the research harness. Across all
three histories and five granularities, the cut released no
complete page from a full-history placement and delivered zero
full-history allocation savings against the matched local selection.
Archive led full-history allocation on tzdata and libiconv.
DF3 mixed led on libsamplerate. The raw fallback benefit on the
isolated libiconv survivor is marginal and specific to retention.

The materializer and bounded page builder reuse the native
translator. Focused checks covered cancellation, damaged and missing
components, proof failure, both existing M4 bounds, and eligible
targets compiled alongside an individually refused target. A
cohort proves reachability and wire identity before publication.
Reopen, source retirement, snapshot expiry, GC, transfer, scoped
repair discovery and the DF8-reader verification exercised the
existing representation format.

For DF10 review, the one-frame 4 KiB span can still activate
multiple source pages. Benchmark replay and physical prefetch
separately. For DF11 review, the selected pages are already dense
in needed decisions. Price changes to their coding and the private
program jointly against the strongest native archive and CDC.
The fixed-catalog result supports keeping DF8 specialized.
