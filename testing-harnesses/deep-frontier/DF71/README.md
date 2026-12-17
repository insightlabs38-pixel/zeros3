# DF71 · Compact root-metadata representation (ZMF4 manifests)

**Baseline:** `research/next` 08fcb4bc (DF69_DF70_INTEGRATED; engine `zeros3.go` e23656a2…). **Candidate:** see STATE.md.
Host: 4 vCPU Xeon Firecracker guest, no CPU PMU (checked once); Go 1.27.0. Base and candidate measured on this host only.

## Cost map (raw/cost-map.txt)
- Per small object a new store kept a 281 B ZMF2 manifest record: UUID and VersionID as 36 B text each (always equal for a PUT),
  32 B hex ETag, 30 B RFC 3339 time, an 8 B total length the rows already give, a 32 B chunk-list hash and, for one chunk,
  an object digest equal to the chunk digest. That is 19% of a 1 KiB-object store, more than the journal frame (133 B).
- Maintenance DEFLATEs those records (the hex compresses), so the compressed cost is ~180 B. The default store keeps them raw.
- LIST reads and decodes a manifest per row for `CreatedAt`; ZMF2 parses RFC 3339 text and hashes the rows for that.

## Change: ZMF4, the manifest generation new stores write (zeros3.go §5, `encodeCompactManifest`/`decodeCompactManifest`)
- Same `manifestV1` value as ZMF2. It uses the identity primitives the compact journal and the namespace checkpoint use
  (`nsParseUUID`, `nsParseETag`, `nsAppendUUID`): raw UUID, version omitted when equal, raw MD5 (multipart `md5-N` as MD5 and
  a varint). It adds an int64 Unix-ns UTC time and an append-only content-type table.
- Dropped: TotalLength (sum of rows), the chunk-list hash (every reader binds manifest bytes by an outer SHA-256), and an object
  digest that equals the only chunk's. Rows are unchanged (36 B), so served and mark paths read them in place.
- Every field has a text fallback, so ZMF4 encodes exactly what ZMF2 encodes. It is canonical: the decoder refuses a text form
  where a compact form exists, redundant versions, unknown bits and noncanonical times.
- A codec shares primitives, not records. The journal root and the manifest keep independent lifecycles.
- **Writer policy** (the DF52 precedent): new stores record `manifest_binary: compact`. The first ZMF4 record raises the
  feature `manifestbin4`, so DF40–DF70 builds refuse the store by name and do not change it. Existing stores keep their writer.
  ZMF2 stays for DF40–DF70 stores and for `ZEROS3_MANIFEST_BINARY=zmf2`, which makes a new store those builds can open. JSON
  stays for pre-DF40 stores, `=off` and legacy copy. All three readers stay. Bundle import raises the generation's feature.
  Authority revert now keeps both manifest features, because the manifests stay; it used to drop `manifestbin`.

## Results (same host; raw/)
- **Physical** (alloc, whole store): 1 KiB objects −13.3% after PUT and −6.4% after maintenance. 16 KiB: −1.2% / −0.8%.
  GOROOT/src (5000 files): −1.5% / −3.2%. The manifest goes from 281 B to 85 B per one-chunk object.
- **Codec** (raw/codec-summary.txt): ZMF4 is equal or better on every shape and operation. For one chunk, encode is 0.66×,
  full decode 0.51×, served parse 0.55× and created-at 0.14× (456 → 63 ns), with 1–2 fewer allocations. With 16 metadata
  pairs it is 0.94–0.97×.
- **Engine** (raw/engine-ab-summary.txt, 4 interleaved rounds with an A/A copy): LIST/1000 0.71× (A/A 0.99) and
  1.07 → 0.86 MB allocated per request; PUT 4 KiB 0.91× (A/A 1.00); open/2000 0.93× (A/A 1.01). GET and HEAD stay within A/A noise
  (served cache).

## Qualification (raw/)
- Codec: differential against ZMF2 over 54 edge manifests in all decoder modes and the served projection; every truncation and
  bit flip of the small records; goldens (6 digests and one record spelled out); `FuzzDF71Compact` 90 s, 21M execs.
- Store (`TestDF71*`): every write path (PUT, metadata, multi-chunk, overwrite, copy, multipart); reopen; gc/repack; deep
  verify. Also mixed JSON/ZMF2/ZMF4 stores, bundle import into a JSON store, the lazy fence, and the DF69–70 build refusing
  by name with the store unchanged. A pre-feature build refuses gc. Legacy copy and authority revert are covered too.
- Focused families: 1,040 tests (raw/qual-focused.txt). validate.sh fast and a strict root-qualify (2164 pass, 263 policy
  skips, 0 unexpected) fail only `TestDF70PrefetchCachedPieces`. That flake also fails 5/30 on the baseline (D71-F).
- Test updates, each recorded inline: older-build compatibility tests (DF40/DF52/DF61) pin `ZEROS3_MANIFEST_BINARY=zmf2`, as
  they pin pack format 1. DF47 counts carried raw records. FB11 checks the source generation's feature. The DF57 fuzz skips
  ZMF4 input. Skip policy gains TestDF65Phases (F27), TestDF67Put/Open and TestDF69Build/OpenRetained, which now print their
  env var. `rgProducerSource` was regenerated; every producer kind digest is unchanged.

## Book (perf-book c880e39)
§8.2 "Packing the data": packing pays where the extra work is cheaper than the memory moved. Here the packed form also
removes work: no hex or RFC 3339 parsing and no row hash. §2.1/§2.3: interleaved rounds with an A/A copy, no fixed threshold.

## Reproduce
`go test -run 'TestDF71' .`; `go test -run X -fuzz FuzzDF71Compact -fuzztime 60s .`; `go test -run X -bench DF71Codec -cpu 1 .`;
`ZEROS3_DF61_CORPUS=synth:5000:1024 ZEROS3_DF61_MAINT=1 go test -run 'TestDF61CostMap$' -v .`; engine: raw/ab.py over
`-bench 'DF57Engine/list/1000'` (and put/4KiB, get/4KiB, head, open) of the base and candidate test binaries.

## Integration DF71–DF72 (raw/integration/)
- `research/df71-72-integration` from 08fcb4bc merges DF71_READY 93836a0f and DF72_READY 5c217461. The only conflicts were in
  the source map, `rgProducerSource` and skip-policy.tsv: regenerated, producer kind digests unchanged, union. The combined
  zeros3.go (3ae25f55) is exactly base plus both deltas.
- Joint lanes found three integration defects, each attributed by arm and fixed in tests (joint-qual.txt):
  - TestDF47PresetKeep failed ~3.5% (DF71 only): a compact manifest may stay raw under a preset context. `Recompress`
    then re-selects the pack, so the setup now screens by benefit (D71-K).
  - TestDF72CompressNearFullDisk had no skip-policy entry. Added the exact entry; it passes on a 24 MiB tmpfs with the DF26/DF28 tests.
  - Retire-all authority lane: 9 CDC-layout tests of DF33/DF46/DF71/DF72 held under ZMF2 only by accident (retired stores keep
    manifests only). They now run CDC-authoritative with ledger rules (auth-arms.txt).
- Final tree, once each: validate fast PASS; strict root-qualify 2175 pass / 271 policy skips / 0 unexpected / 0 failing;
  authority native 109/0, retire-all 2065 pass / 260 skips / 1 fail (Q60-1); joint `-race` (DF71/72, B4, G1, FB03/05/09,
  DF20/47/57) PASS; static PASS; standalone amd64/arm64. authority-race: not run. Ledger: every invariant has a passing declaring test; the DF64 gap is prior (D71-G).
- Q60-1 (q60-1.txt, D71-Q): prior heap fault, reached only on panic unwinding in repack staging (0/6 without the
  simulated crash). Compact manifests raise its rate there: GOGC=5 base 2/6, integrated 12/12; default GOGC 0/10 vs 1/10. Not repaired.
- Panel (panel.txt): the cost map matches DF71 alone (synth 1 KiB −13.3% / −6.4% after maintenance; GOROOT −1.5% / −3.2%).
  DF72 is neutral here, because this harness's maintenance compresses anyway. Engine vs base: LIST 0.68× (A/A 0.96), PUT
  0.93×, open 0.94×, GET/HEAD within A/A.
