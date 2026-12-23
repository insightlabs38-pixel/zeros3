# DF137: two-level references, and packs that are rewritten when they repeat one another
Baseline research/next 6a8f1808 (DF132-DF135, engine 09f279f0). Contributor slot 2; DF139 integrates, qualifies and publishes. Engine blob 4d6b34a8 (measured and
tested as 134950ee, which differs in one comment and the source map).
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 10^3 bytes of allocated store files without the disposable plan cache.
**Outcome: a two-level grammar per pack replaces DF132's flat reference, on by default, and online maintenance rewrites sealed packs together once they repeat one
another. Deeper hierarchies are rejected.**

## Where a flat reference lost (raw/screens.txt; nine development stores)
- Records of a family take the same phrases in the same order. Their copy lists repeated, and cost more than the literals: 734 against 419 KB (CLDR dates).
- One scale of 300-byte segments misses near copies. Packs of Vue and TensorFlow.js flavours got no reference although xz took 36-49% of them.
- A reference serves one pack. Six packs of a retained history (4.0 MB, 0.7 of it dead) came to 2.6 MB rewritten as one, and nothing in
  maintenance could see it.

## What was built (zeros3.go, section 4b4 and maintMergeRepeats)
1. **Phrases and phrase sequences.** Pages hold the repeated content (codec 12, 64 KiB, static coder). A context of at most 16 KiB (codec 13) holds what the records'
   programs repeat; all are coded with it. A record (codec 14) is its copies as columns, whose gaps do not depend on the literals, then literals. Depth is
   two by construction: a read needs its record, the context and its pages.
2. **A scale per pack.** Four variants (segments of about 300, 100 or 50 bytes that two records hold, once, with gaps up to 256-4096 bytes between them) are priced on a
   sample, half of it training the context. A reference and each record must save a sixteenth; a page must supply a record 512 bytes.
3. **Joint rewrites.** Each sealed compressed pack is read once per process into a sketch (1 in 64 segment hashes with their stored cost). A group is rewritten when that frees a
   quarter of the bytes read, dead bytes counted, so writes stay under three times what they free. The estimate misses near copies: true gains were about twice as large.

## Held-out results: collections over S3, online maintenance, three quiet days; every object read back, `verify -deep` clean
**Set 2** (fixed before its fetch, nothing changed after it; two interleaved runs per arm; raw/held2.txt)

| collection | objects, MB | baseline KB | new KB | |
|---|---|---|---|---|
| tekton CRDs, 6 releases | 48, 8.9 | 283 | 246 | **-13%** |
| AWS SDK client, 4 releases | 576, 2.1 | 385 | 336, 340 | **-12%** |
| CLDR names (locale JSON) | 2699, 32.5 | 2806, 2839 | 2531, 2535 | **-10%** |
| highcharts builds, 3 releases | 282, 62.7 | 5267, 5448 | 4948, 4731 | **-10%** |
| oxlint native addon, 3 platforms | 6, 88.5 | 30200 (5 of 6 runs) | 27240 (5 of 6) | **-10%** |
| knative CRDs; dayjs locales; preact | 42; 1144; 18 | 225; 547; 119 | 215; 522; 115 | -3 to -5% |
| fonts (control) | 112, 1.5 | 895 | 891 | 0 |

- oxlint: the optimizer has two outcomes on this input. Both engines reached the smaller one (20390 KB, versions as deltas) once in six runs.
- Packs alone shrink more (tekton -26%, AWS SDK -22%); journals and file system blocks are the rest of small stores.

**Retained lifecycle** (each epoch adds a release and deletes the one before the last three; two runs per arm)

| | baseline | new |
|---|---|---|
| set 2, 6 families, 6 epochs: mean store KB | 4361, 4387 | 3544, 3622 (**-18%**) |
| at the end | 2015, 2015 | 1483, 1565 (**-24%**) |
| maintenance CPU, s | 54.5, 52.5 | 56.7, 60.4 (**+9%**) |

**Development** (17 collections, one step before the page floor): -11%, CPU +9%; CLDR numbers -27 to -31%, k8s data -24%, Vue and TensorFlow.js -16%. Eight-family lifecycle: mean -15%, CPU +7% on the final engine (-18%, +16% one step before).

**Set 1 failed freeze 1** (raw/held1.txt). Its stores were 0 to -15%, but in one lifecycle run every maintenance pass failed: a record of 11 bytes was coded in 11, and publication
refuses that. Nothing was lost; nothing was reclaimed either. Fixed, tested, and set 1 counts as development data.

**Reads** (in process, set 2)
- The first read of an object by a fresh process: 0.6-1.5x of the baseline by family, 0.8x on CLDR, 0.6x on highcharts; 2.8-3.2x (+0.4 ms) on the small AWS SDK files.
  Where a pack had no reference before, it costs about +1 ms (Vue, TensorFlow.js: 0.6-0.8 to 1.3-1.6 ms; set 1: CLDR units 1.6 to 2.8, highlight.js 0.08 to 0.40).
- Warm 4 KiB reads and reading every object in turn are level (0.8-1.2x; dayjs in turn 10 to 19 us an object). Relative records decode at 0.35-2.5 GB/s once their pages are there.

**Release histories** (native files, bundles, a source tree, wheels; control): store +0.4 to +1.3% at the end, equal on average; **maintenance CPU +10%** for nothing gained.

## Tried and not kept (raw/screens.txt, raw/dev.txt)
| | |
|---|---|
| pages relative to earlier pages, 2 to 5 levels (hierarchical relative Lempel-Ziv) | 0-15% of the pages on seven packs, 22% on k8s; a page then needs 1 to 8 |
| a reference grown only by what it cannot yet supply | larger than keeping each segment once in 9 of 10 packs, by up to 36% |
| a third level: programs relative to a reference of programs | 0-4% of a pack, mostly under 1%, for another set of pages per read |
| contexts of 4, 8 and 32 KiB; two contexts | 16 KiB is best or within 5% of the programs' bytes, CLDR and prometheus CRDs apart (32 KiB: 6-7%) |
| no page floor | 15 pages a record instead of 4, 1.4% smaller |
| no deltas, references alone | about the size of deltas and plain packs together: the planner was left as it is |

Read: Bille et al., Random Access to Grammar-Compressed Strings (O(log N) access needs an index over every rule; here a bound of two levels needs none); Hierarchical Relative
Lempel-Ziv (SEA 2023: average depths of 9 to 100, whole-file decoding only) and its 2026 successor; perf-book chapter 8.

## Limits
- Gains need several retained versions or variants that deltas have not taken already. Media, one-version stores and native histories gain nothing and pay the CPU.
- No reference spans packs, and packs of 32 MiB of content or more are not merged. Joint rewrites stay in the hot tier.
- A damaged page or context makes the records that use it unreadable, as before, now 64 KiB at a time; repair fetches them by digest.
- After a restart the sketches are taken again: one read of each compressed pack, 32 MiB of content a pass. One host.

## Tests (raw/suites.txt). No fast, authority or other blanket gate was run
- Freeze 2, both modes: 3776 pass, 1 fail (a heap bound that breaks beside other suites; passes alone, on the baseline too). Race clean. Fuzz 160,000 runs.
- zeros3_df137_test.go: 11 tests; zeros3_df132_test.go now covers both generations. testdata/df137 holds a store the baseline engine wrote: read, verified, rewritten.
- The suites found one crash of this work (a rewrite without compression); fixed. Seven older fixtures use `noPackRefs`: their small records would now share a reference (20-29%
  smaller where measured) or an older build opens the store at the end. TestDF132Damage has a second family, since pages are larger. No assertion was weakened.
- For DF139: TestDF31OnlinePlacementLifecycle fails about once in 200 runs under load on the baseline.

## Interfaces for DF139
- **Taken: pack codecs 12, 13, 14; store feature `packref2`.** Codecs 8 and 9 are read, not written. `isRefRecord`, `isRelRecord`, `packRefs.decode`, `refLayout`.
- `packCompressor.ref`, `rel`, `prior` (a doomed pack's payload reused by `encodeAlone`; the coder may be nil). A numeric pack record (codec 11) should compete in `encodeAlone`,
  and `priorAlone` and `transportPlain` must name it. Raw packs it leaves behind are no candidates of `maintMergeRepeats` (compressed ones only).
- `maintMergeRepeats` runs between the raw screen and `maintMergeSmall`; report field `repeat_merged`. Regenerate the source map and producer sums on the combined tree.

Commands: `export S=<scratch>` with bin/, c/, runs/; DF132's fetch132.py with code/held*.tsv; code/bld.sh, life.sh, rd.sh; sumstore.py, sumrd.py, DF132's sumcol.py; labs: file headers.
