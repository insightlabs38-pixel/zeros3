# DF194: pack references read by the unit

Baseline research/next 63e85fbd (DF188-DF191, engine 6979dffe). Contributor slot 3; DF195 integrates, qualifies and publishes. Measured engine: commit c3c341a4; the candidate differs from it in comments and one redundant check.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. **Outcome: a first read of a record that shares content with its pack decodes 36 KB of the pack's reference instead of 173. Random 4 KiB reads of a 656 MB held-out store take 25-30% less
CPU with default memory and 30-59% less with a 128 MiB limit, at the same store size. Maintenance pays 4% more CPU.** New pack codec 16 behind store feature `packref3`; older packs read as before.

## Where reads cost (raw/costmap.txt)
After maintenance nearly every small object is stored relative to a reference that its pack built from repeats (DF132, DF137): 93% of the sampled reads in a settled store of six collections. A first 4 KiB read took 0.70 ms
CPU there against 0.05 for a record that stands alone, and 2.2 against 0.45 for deltas, whose programs and bases are such records too. The record needs about 4 KB of the reference, spread over 3 to 9 pages of 64 KiB,
and each page is decoded, hashed and cached whole.

Compared on the packs' own records (raw/screens.txt; reference and records, bytes against the pin):

| | bytes | KB decoded for a record over 4 KiB |
|---|---|---|
| pages of 64 KiB (pin) | 0 | 241 |
| a floor of 2 KiB a page | +7.5% | 163 |
| pages of 16 or 8 KiB, coded alone | +13%, +13 to +20% | 99, 66 to 81 |
| the reference reordered by common use (recursive bisection) | +7% | 232: the order of first appearance is already better |
| **units of 8 KiB against an anchor** (built) | -0.5% | 3.7 times less (mean per pack, summed over the packs) |

## What was built (zeros3.go, section 4b4)
1. **Anchor.** A reference of more than 128 KiB starts with 32 to 64 KiB of what its pages have most in common (COVER). Records copy from it where they can.
2. **Units.** The other pages are cut into 8 KiB units, each coded with the anchor as its only history, under codes the page declares once, with a digest of 16 bytes. A read decodes the units it copies from. A unit that would
   give a record under 512 bytes is not used; the encoder looks for the same bytes elsewhere first.
3. **Page cache** (16 MiB as before) keeps units. A page missed a second time is decoded to its end while the cache has room, and by the unit again if another unit of it is damaged.

Proof is unchanged where it counts: every record still proves its full SHA-256; publication and `verify -deep` prove whole pages by their names in the index. New: a cached unit was checked against 128 bits of its own digest,
where a cached page was checked against 256.

## Held-out results (code/HOLDOUT.md, fixed before the fetch; 15 families, 656 MB, stores written by the online scheduler; raw/)

| medians of 3, us: pin, new | CPU | p50 | p90 | p99 |
|---|---|---|---|---|
| 4 KiB of any object, default memory | 88, **62** | 23, 21 | 190, **100** | 613, 471 |
| ... of objects over 32 KiB | 213, **154** | 44, 40 | 473, 362 | 1159, 940 |
| ... the same, Zipf 1.0 | 120, **90** | 24, 23 | 245, 186 | 963, 790 |
| 64 KiB of objects over 32 KiB | 431, **342** | 148, 139 | 698, 583 | 2096, 1926 |
| whole objects, at most 1 MiB of each | 153, 126 | 25, 23 | 207, 126 | 937, 948 |
| 4 KiB, GOMEMLIMIT=128MiB, any object | 307, **126** | 169, **63** | 431, 211 | 888, 629 |
| ... over 32 KiB; Zipf 1.0 | 433, 282; 200, 140 | 59, 53; 30, 28 | 753, 579; 454, 351 | 1786, 1380; 1297, 1083 |
| **first 300 reads of a process**, any object | 261, 245 | **42, 64** | 405, 413 | 963, 984 |
| ... over 32 KiB | 684, 644 | **318, 368** | 949, 889 | 2255, 2110 |

The pin's store read by the new engine: CPU 0.93-1.03 (A/A 0.94-1.08), whole objects 1.12 (A/A 1.07). Two life cycles per engine: store at the end 62.21 to 62.10 MB, mean 52.5 to 52.4 (level); written -0.5%;
maintenance CPU 604, 603 to 635, 625 s.

**Expectations.** Met: store size; reads under a memory limit and by default; decode work (4.8 times less); older packs. **Missed: maintenance CPU +4.4% (bound 3%); the median of the first 300 reads (+16 and +52%, bound 10%;
their mean CPU is level).** The first read of a pack now also decodes its anchor. The added maintenance CPU is mostly the choice of the anchor.

## Limits
- With every cache emptied before each read the gain is gone (an early build with a 64 KiB anchor: p50 240 to 460 us). It shows once the anchors are in memory, and is largest where the references of a store exceed the page cache.
- **A damaged anchor makes every relative record of its pack unreadable**, as a damaged context already did; a damaged page used to cost only the records on it. Units cost less than pages did. Sets, peers and repair work as before.
- References of at most 128 KiB keep plain pages. Existing packs change when maintenance rewrites them; `repack -apply -recompress -max-live-percent 100` does it at once (0.2% smaller on the development store, 5.0 s against the pin's 4.7).
- Reads were measured in process, on one host, not over HTTP. Offloaded packs fetch the anchor too, at most one request more a pack; not measured. "Atlas" is in no branch; perf-book was not consulted.

## Tests (raw/tests.txt, raw/defects.txt). No fast, authority or other blanket gate was run
- zeros3_df194_test.go: 8 tests and a fuzz target: units against their pages, damage, layout, life cycle with older packs, transfer, tiers and a remote body, joined packs, the page cache. All 13 planted defects are caught, one only after a
  test was added. 80 named neighbours pass in both storage modes; race and fuzzing clean. The pin's binary refuses a new store by the feature's name.
- One test found a defect of the first build: a page decoded ahead failed as a whole when a unit nobody had asked for was damaged. Fixed before the held-out run.
- FuzzDF159Parts now also draws codec 16.

## For DF195 (and DF192, DF193)
- **Taken: pack codec 16, store feature `packref3`.** No section, flag, command, route or report field. `decodeRefRecord` has a parameter more (the anchor); `packRefs.fetch/locate/unit`, `packRefEnc.span/pageCodec`. New packs with a larger
  reference raise the store's feature list on the first rewrite.
- Planner prices are untouched. DF152 found that shared prices in serving plans would save 8% of the bytes if a relative read cost less than a delta level (0.6 ms); this may now hold (IDEAS 1).
- Regenerate the source map and producer sums on the combined tree; add the costs of 8 new tests (seconds in raw/tests.txt). One fixture line changed in zeros3_df132_test.go twice: the new parameter, and a second page that may be units.

Commands: `export S=<scratch>`; code/life.sh, build.py, tr.sh, tab.py (headers); data by DF155's fetch155.py with code/held.tsv.

