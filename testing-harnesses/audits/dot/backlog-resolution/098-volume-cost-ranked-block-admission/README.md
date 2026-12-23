# F46: competitive, cost-ranked authenticated block representation admission

**Held architecture policy research; exact candidate and physical results retained.** Same DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e` and exact two 96MiB ext4 images from unit094 (original SHA-256s in raw). After unit096 established the whole-record versus 4/16KiB authenticated block codec frontier, the goal here is to choose individual 16KiB blocked representations only when they pay, without requiring users to manually set a filesystem-wide codec or changing any content identity.

For each actual file/gap chunk, compute the current exact native whole static price and actual native blocked-16KiB price independently. A candidate is eligible only if the existing native coder independently emits a blocked record for the exact bytes (no forced raw-block structure or change to verification). Pack selected representations with the unchanged native pack format, verify each record through native publication and verify full exact assembled image, then 192 reproducible 4KiB ranges using the actual authenticated native span reader and verified whole fallback. The joined complement map is unchanged; every shared file digest remains identical.

## First pass: local per-record price premium

Fixed 0%, 2%, 5%, 10% extra price caps on a single record. At 0/2% neither image accepts any additional blocked record. At 5%, each admits two; at 10%, each admits 33. On image A the 10% per-record cap costs 113,576 extra overall bytes (+0.58%) but changes mean decoded amplification only 18.69→18.35× and leaves p95 at 64×. Image B similarly gets only limited benefit. A cheap local relative-cost threshold misses records that cover many image offsets and provide much more read-work relief.

## Second pass: global premium ranked by exposed bytes

Use an independent prospective geometry model for uniformly located 4KiB image reads, not the actual evaluation sample. A chunk's exposed bytes are summed across the exact image recipe slices plus a boundary allowance; expected decoded-byte work avoided is proportional to exposure and native chunk size beyond one 16KiB block plus request span. Rank eligible records by that estimated work saved per additional actual stored byte. Honor one global storage premium (basis points of exact native incumbent prices). Cost-neutral eligible records are allowed. Budget is a research selection criterion, not a hard store limit or user-facing switch. Both images use identical frozen ranking and thresholds.

| Global additional storage budget | A: actual combined bytes / mean amp / p95 | B: actual combined bytes / mean amp / p95 |
|---:|---|---|
| 0% | 19,421,691 / 18.69× / 64× | 19,919,815 / 17.80× / 64× |
| 0.5% | 19,518,392 / 14.52× / 64× | 20,019,116 / 13.95× / 49.09× |
| 1% | 19,615,163 / 13.27× / 53.64× | 20,118,242 / 13.13× / 46.48× |
| 2% | 19,809,549 / 11.46× / 42.81× | 20,317,747 / 12.00× / 45.38× |
| 5% | 20,391,329 / 8.35× / 33.23× | 20,914,635 / 9.66× / 36.87× |

The 1% global lane reduces mean 4KiB decoded amplification roughly 29%/26%, substantially better than the local price criterion. The 5% lane reduces mean 55%/46% while preserving physical archive sharing, below the all-blocked-16KiB 14% premium in unit096. It also cuts p95 amplification significantly. Actual extra physical size remains inside the modeled budget in both cohorts. Each arm reproduces whole image bytes and all ranges; actual native partial reads and traced stored payload reductions are in raw evidence. These are controlled uniform read-price experiments on real image bytes, not observed live guest demand or a universal global optimal solution. A deployed policy should learn hot ranges and mix sensitivity rather than use coverage alone, and must consider rewrite and shared root placement.

No native production policy or typed volume root was added; the native existing codecs and verification were exercised unchanged. This is a more promising design than per-record percentage alone, and a natural complement to measured read heat. Reproduce with exact owner Go 1.27.0, the two unit094 images and verified extent catalog, and the three source files in code. Set ZEROS3_EXT94_ROOT and run TestBacklogExt98 and TestBacklogExt98Budget. First local-premium and extended global-budget native panels passed. No cumulative work.
