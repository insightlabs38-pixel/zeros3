# F12 report: engine architecture, technical debt and implementation quality

Audited source `e8e86c5` (DF27 close; zeros3.go identical to the qualified `fcc250c`),
133,158 lines, Go 1.27.0. Audit branch `audit/df-f7-f14`, directory `testing-harnesses/audits/F12/`.
Evidence classes: **R** reproduced real engine behaviour (overlay test on the audited source),
**S** source inspection, **I** tool inventory (code/srcmap), **P** candidate patch measured.
No CRITICAL or HIGH finding. Full test suite NOT RUN.

## Source map of the interactions that matter here

Line numbers are at e8e86c5. The header source map (lines 81-147) is accurate up to line 114094
(`main`); see F12-005 for the 19,000 lines after it.

- **Optimizer pass** (16e1, DF24/DF27): `AuthorityOptimize` 88989 -> `rgBuild` (scans every live
  manifest, `authLoad` 76119 for every authority record, scope test by `slices.ContainsFunc` over
  `pol.scopes`) -> `extRefs` 86134 / `addCurrent` 86209 / `cdcOpt` 86152 -> `physChunk` 78585, which
  for raw packed and loose chunks calls `casRead` 1682 (SHA-256 verified) and `packPriceLen` 11810
  (DEFLATE level 6) with a memo that lives for one call -> generate, solve (`rgEval.objective` 85728),
  apply through the DF24 plan cache (`rgPlanCache` 89306).
- **DF27 scheduler** (13d4, 34756-35183): commits `note` dirty families (bucket + prefix); `take`
  hands out due scopes after settle/max-delay; past `optSchedFamilies = 1024` it `collapse`s to a
  whole-store pass; `finish` applies backoff and duty gap; work is bounded by `WorkBudget` slices.
- **Remote tier** (13g, DF22/DF23): `remoteStoreFor` 37182 builds one client per store root in the
  process-global `remoteStores` map (HTTP transport, memory page cache, disk page cache
  `remoteDiskCache` 37800-38064 with one file per remote object); `Store.Close` 21176 and
  `RemoteInit` 38959 only delete the map entry.
- **Caches** (16 separate implementations): locRowCache, packFDCache, manifestCache,
  nsPageCache, verifiedBodyCache, remote memory and disk page caches, chunkCache, projectionCache,
  repReadCache, authWinCache, authPlanCache, authIdxCache, rgPlanCache, winCache, ncNumcoreWinCache.
  Eight have their own environment size knob; each is sized separately.

## Findings

| ID | Sev | Class | Summary |
|---|---|---|---|
| F12-001 | MEDIUM | R, P | A DF27 slice scoped to one family costs about an unchanged whole pass and grows with the store (0.65 s / 35 MB at 1,024 contents, 2.71 s / 139 MB at 4,096): every out-of-scope raw chunk is re-read and DEFLATE-6 compressed to price it, every pass. Patch: content-addressed price memo, identical plans, 0.32 s / 4.4 MB at 4,096. Residual O(store): manifest scan, authority reload, O(N x scopes) scope test, and the 1,024-family collapse. |
| F12-002 | LOW | R, P | `Store.Close` leaves the remote disk-cache files open until GC and the client's connections up until the 90 s idle timeout. Patch closes both. |
| F12-003 | LOW | R | Identical plan-only passes report objectives that differ in the last bits (2 values in 20 runs, spread 9.3e-10, plans identical): `rsum`/`wsum` are updated incrementally in a run-dependent order. Most acceptance tests use a margin (`j0-1`, `bestJ-1`, `1e-6`), but 85562, 87905, 88703, 88723 and 88947 compare exactly, so an exact tie could resolve differently between runs. Decision impact UNCONFIRMED. |
| F12-004 | MEDIUM | R, P | The remote disk cache holds one open file per cached remote object, bounded only by bytes: up to 65,504 handles at the default 1 GiB. 21,000 one-page objects exhausted a 20,000-handle limit and an unrelated open failed with EMFILE. Needs remote offload, sparse reads over that many objects (about 160 GB if objects are the default 8 MiB bundles) and a handle limit below about 65,500. Packs are capped at 256. Patch: LRU-closed handles, cap 256. |
| F12-005 | LOW | S | Lines 114168-133158 (about 19,000, 14% of the file: model kind 8, structured codec cores, Z4 A4 managed codecs, two blocks marked "DRAFT ONLY") sit after `main` under section 17 "Lifecycle / main" and are missing from the source map; "section 13d3" is cited five times but is an unnumbered sub-heading inside 13d2 (33312). |
| F12-006 | LOW | I | 33 functions, about 640 lines, are referenced nowhere (largest `repIRMaterializeRange` 240, `ncNumcoreObject.DecodeTo` 108, `dwDcoreSelect` 45); 66 more (982 lines) are test-only, some of them false positives reached by interface dispatch (`ServeHTTP`, `Less`, `Unwrap`). Name-based; `crc64NVME.BlockSize` excluded as a `hash.Hash` method. |
| F12-007 | LOW | S | Three level-6 DEFLATE writer pools and four helpers do the same thing: `xdFlatePools[6]` with `xdDeflate`/`xdDeflateLen`, and the extracted cores' own `dwDcore_flatePool`, `ncDcore_flatePool`, `dwDcore_deflateLen`, `dwDcore_deflateBytes`, `ncDcore_deflateBytes`. Same stdlib writer and level, so output is identical; consolidation is safe. |
| F12-008 | LOW | I, S | 95 mutable package-level values and 13 function hooks configure the engine process-wide; the remote client and its caches are keyed by store path, so two stores in one process share remote settings and a Close or RemoteInit on one affects the client the other uses. |

Not pursued (UNCONFIRMED): a possible put/forget race in `remoteDiskCache` that would leave
`used` too high (a slot accounted on an entry already removed); bounded by eviction, no repro.
Hygiene note: `zeros3_fb12_records_test.go` at e8e86c5 is not gofmt-clean.

## Duplicate and superseded mechanisms

| Mechanism | Instances | Disposition |
|---|---|---|
| DEFLATE pricing/writer pools | xd pools (levels 0-9), dwDcore and ncDcore level-6 pools and helpers | Consolidate (F12-007, DF29). Byte-identical by construction. |
| Inflaters | `inflateExact`/`inflateBounded`/`inflateInto` (4b, exact replay), `xdInflate`/`xdInflateDict`, `repGTinflateZlibFrom` | Retain: different contracts (exact replay with dictionary, bounded decode, zlib stream for git packs). Share bound checks only. |
| Range coders and entropy | LZRC `rcDec`/`rcEnc` (DF23 codec 6/7); Brotli and ZS Huffman tables in extracted cores | Retain: format-bound. Any merge needs byte-identical differential tests over stored records first. |
| Chunk pricing | `physChunk` per-call memo; plan cache; now the F12-001 memo | Keep one content-addressed price source (the F12-001 memo) and let other callers use it. |
| Caches | 16 implementations, 8 size knobs, separate eviction code | Do not merge semantics; share a budget registry and accounting (DF31, ADR-MNT-02). |
| Extracted research code | Q9/Q10 "DRAFT ONLY" adapters, unreferenced ported functions | Keep what is reachable or format-bound; delete the unreferenced part after a format check (F12-006). |

Negative findings (intentionally retained): separate exact-replay inflaters, format-bound coders,
and per-cache eviction policies whose invariants differ (verified-bytes caches, disposable plan
cache, page caches) should stay separate abstractions.

## Complexity and risk

- Optimizer slices are O(store) in manifests, authority records and out-of-scope references even
  with the F12-001 patch; the memo removes the dominant O(store bytes) re-read and recompression.
- Remote disk cache: open handles O(cached objects) before F12-004; byte eviction scans all cached
  objects per victim (O(F) per eviction, unchanged by the patch).
- Process-global configuration makes multi-store processes and tests order-dependent (F12-008);
  the DF22 tests already have to save and restore `remoteDiskCacheBytes`.
- Migration risk is lowest for the three patches (no format change), medium for scope-proportional
  slices (changes what the solver sees), highest for codec consolidation (format-bound).

## F6 ADR applicability

- ADR-MNT-02 (one scheduler, separate budgets, debt-driven): still applicable. DF27 added a second
  scheduler for optimize with its own budget; F12-001 shows its slice cost does not follow its scope.
- ADR-INT-01 (one error model, one verified record-transfer primitive): still applicable; the
  duplicate DEFLATE helpers and three inflate entry points are the kind of drift it targets.
- ADR-META-01, ADR-FMT-01, ADR-LOC-01, ADR-PUB-02: not re-assessed by F12 (outside the covered
  paths); nothing seen here contradicts them.

## Ranked plan

1. **DF29, low risk, measurable now:** F12-001 memo, F12-004 handle cap, F12-002 close (patches
   here); a scoped-slice cost gate (unchanged one-family slice under 0.5 s and 10 MB read at 4,096
   contents with the F12 overlay) and the price-memo differential test; F12-007 consolidation.
2. **DF30, optimizer structure:** make slices proportional to scope: keep a per-family summary of
   out-of-scope references updated by commits (DF27 already tracks dirty families), load authority
   records incrementally, match scopes with a map, and revisit the 1,024-family collapse. Make the
   objective deterministic (recompute at decision points or integer micro-units) and add a
   determinism test (F12-003). Gate: DF24 plan-cache tests, identical plans on the F12 differential
   test, cost gate at 4,096 and 16,384 contents.
3. **DF31, structure and maintainability:** per-Store configuration and a Store-owned remote client
   (F12-008, subsumes F12-002); a cache budget registry; a generated, test-checked source map and
   numbered sections for the extracted cores (F12-005); delete unreferenced code after a format
   check (F12-006). Gate: full suite, gofmt, srcmap check.

## Coverage and limits

Covered: source inventory of the whole file by Go AST (functions, sections, globals, environment,
calls, name references); optimizer pass and DF27 scheduler traced and profiled; remote client
lifecycle and disk cache traced and reproduced; DEFLATE helper duplication read. Not covered:
line-by-line review, ingest/CDC, journal, locator, GC/repair, replication and HTTP paths beyond the
source map; no real remote, no provider interoperability, no power-loss claims. Workloads are
synthetic text families up to 4,096 contents. Normal and race test passes do not prove the absence
of races. Measurements share the machine with the F11 audit session; CPU time and bytes read are
reported because they are less sensitive to co-location than wall time.
