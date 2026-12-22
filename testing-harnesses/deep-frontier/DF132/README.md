# DF132: references constructed from collections
Baseline research/next 7d140c33 (engine ed6336f9). Contributor slot 1; DF135 integrates, qualifies and publishes. Engine blob 30d4ba43.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 10^3 bytes of allocated store files without the disposable plan cache, unless marked otherwise.
**Outcome: a reference per pack, built from what its records repeat, is adopted and on by default. References in the delta graph are rejected.**

## What was missing (raw/screens.txt)
- The engine already had unnamed bodies as bases (B8 streams), up to 4 bases and depth 4. With those limits the archive planner reaches what
  unbounded bases give, so more coverage in the graph buys little. A composite pin (one base made of chunks of many members) lost to
  four ordinary bases on bytes and on modeled reads.
- The loss was elsewhere. The default profile stores small collection members alone, because a delta adds a record to every read and about
  400 bytes of metadata. Hot packs then code each record alone; only records up to 4 KiB shared a 16 KiB context.

## What was built (zeros3.go, section 4b4)
- When maintenance stages a hot or warm pack it cuts the records into content-defined segments (about 300 bytes) and keeps each segment that two records
  hold, once, in order of appearance: at most 8 MiB, in 32 KiB pages (codec 8). Records become copies out of it plus literals (codec 9).
- A sample of the batch must show that it repays its pages, or nothing is written. A quarter of the batch is looked at first; packs without repeats stop there.
- The pack owns its reference: they are written, verified, moved, offloaded, repacked and deleted together, and nothing outside names it. Appends never
  touch it; new members get their own pack until ordinary maintenance merges packs. Every record still proves its SHA-256.
- A read decodes only the pages it copies from, in parallel, through a 16 MiB page cache. Store feature `packref1` fences older builds.
- The optimizer prices such a record at its independent cost, and a pack's reference counts as live only as far as its records are (next section).

## Results: collections stored over S3, online maintenance, then three simulated quiet days; every object read back, `verify -deep` clean
**Second held-out set** (fixed before its fetch, nothing changed after it; two interleaved runs per arm, equal to 2%; raw/coll-second.jsonl):

| collection | objects, MB | baseline KB | new KB | |
|---|---|---|---|---|
| cldr-numbers (locale JSON) | 2834, 75.4 | 9970 | 4157-4223 | **-58%** |
| gateway-api CRDs, 5 releases | 112, 11.1 | 745 | 492 | **-34%** |
| crossplane CRDs, 4 releases | 84, 4.2 | 365 | 279 | **-24%** |
| mermaid bundles, 2 flavours, 4 releases | 694, 59.3 | 4481-4485 | 3572 | **-20%** |
| ast-grep native addon, 4 platforms | 8, 66.2 | 21291-21299 | 18821-18825 | **-12%** |
| OpenAPI of 3 server versions | 3, 33.3 | 1135 | 1049 | -8% |
| @types/node; woff2 fonts (control) | 178; 324 | 713; 2474-2478 | 713; 2478 | 0 |

Maintenance CPU over the whole set, both runs: 89.5 to 97.4 s (+9%). Development set (one run): CRDs 868 to 455 KB, k8s API data 512 to 299, locale dates 2253
to 1565, Vue builds 963 to 963.

**The first held-out set failed the first freeze** (raw/coll-hold.jsonl): seven families were -29% to +3%, but formatjs-locale (508 files, 128 MB)
grew **80%**. Two causes, both fixed: the planner saw the small relative records as the price of the content and kept far more chunk bases;
and half-dead packs were kept because their reference counted as live. The final rules give 6906-7844 KB there (4 runs) against
7123-8294 (4). That set counts as development data.

**Retained lifecycle** (each epoch adds a release and deletes the one before the last three; two runs per arm; code/col.sh):

| | baseline | new |
|---|---|---|
| held-out (4 families, 6 epochs): mean store KB | 4499, 4543 | 4342, 4063 (**-7%**) |
| the same, at the end | 4940, 5038 | 5186, 4428 |
| maintenance CPU, s | 27.6, 28.5 | 28.6, 30.2 (+5%) |
| development (3 families, 8 epochs, first freeze): mean KB; CPU | 1979, 1961; 26.0, 25.7 | 1630, 1575 (**-19%**); 28.2, 29.6 (+12%) |

The end state swings with the time of the last rewrite, in both arms. **Release histories** (DF125 life lane, dev corpus): 34.6 to 34.4 MB, maintenance
CPU 20.5 and 22.4 to 22.0 and 21.6 s: level.

**Reads** (in process, held-out, raw/second-read.txt): the first 4 KiB read of an object by a fresh process costs 0.4-0.9 ms
more where references are used (2-4x: mean 0.53 to 1.10 ms on the gateway CRDs, 0.56 to 1.24 on the locale files); whole objects 0.3-1.3 ms more, large native files up to 7 ms. Reading every object in turn and warm 4 KiB reads are level.

## Tried and not kept
- Composite pins; charging each record a share of its reference (plans ended 7-13% larger offline); its own bytes as price (the 80% above).
- Pages of 16 or 64 KiB: bytes within 4%, first reads within 20%. A second copy of the reference, as pack dictionaries have: it would cost about 30% of
  what the reference saves on the CRDs. A damaged page makes the records that copy from it unreadable, like a damaged base; repair fetches them by digest.

## Limits
- Gains need several retained versions or variants. One live version, media and already deltified histories gain 0-2%.
- No reference spans packs, and raw packs that DEFLATE cannot shrink are not looked at (IDEAS 1 and 2). One host; timing of passes moves single runs by 15%.
- Existing packs change only when maintenance rewrites them. The feature stays recorded once used, like `packlocaldict`.

## Tests (raw/suites.txt). No fast, authority or other blanket gate was run
- zeros3_df132_test.go: 10 tests and a decoder fuzz target (paid and refused references, equal packs at any worker count, damage of page, record and index, SIGKILL
  around publication, overwrite, delete, repack, tier moves, bundle, remote offload, online replacement under readers). Race clean; 307,000 fuzz runs.
- Suites that write packs (code/suite.sh, suite2.sh) on the second freeze, both modes: 2 failures, `AdaptivePolicyByDataClass` (a report count, fixed after,
  and its fixture, below) and, only in retire-all beside three other suites, `AWSChunked_LargeObjectBoundedMemory` (a heap bound; 3 of 3 alone, not compared with the baseline).
  The final blob differs by that count; the pack, repack, compact, dictionary, producer and DF132 tests were run again on it, both modes, 0 failures.
- Fixtures: `noPackRefs` in AdaptivePolicyByDataClass (its "incompressible" class repeats itself across chunks) and AuthorityStreamAndIQ3FeaturesRefuseOlderBuilds
  (an old build opens the store at the end); removeChunkAnyLayout decodes relative records. No assertion changed.

## Interfaces for DF135 (and DF137/138)
- **Allocated here: pack codecs 8 and 9, store feature `packref1`.** A new codec needs `checkPackLengths`, `decodePackPayloadD`, `packInfo.count` and
  `publishCheckedPack`, as these do. `isPackDict` now includes codec 8. A coder for hot records should also be tried on programs (`encodeRel`) and pages.
- `packCompressor.ref`, `choosePackReference` (memory: up to 32 MiB of the batch), `packRefOn` (`ZEROS3_PACK_REFERENCE=off`), `physChunk`, `packUsage.livePhysical`.
- Source map and producer sums were regenerated here for this tree; regenerate them once on the combined one.
- Strongest leads for DF137: near-copies inside the reference, and a second level of pages. Hoobin, Puglisi and Zobel (PVLDB 2011) sample their dictionary
  uniformly and leave 16-40% of it unused; choosing repeats avoids that, and a dictionary that lives in its pack avoids their re-encoding on update.

Commands: `export S=<scratch>`; code/fetch132.py, variant.sh, coll.sh + sumcoll.py, colpanel.py + col.sh + sumcol.py, reps.sh, order.sh, packs.py (headers).
