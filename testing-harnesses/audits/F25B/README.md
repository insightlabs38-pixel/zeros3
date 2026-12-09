# F25B: deep storage frontier

Verdict: **P2 (ZMF3 compact manifests) RECOMMENDED as an opt-in; P1 (dictionary selection) NOT RECOMMENDED.**
Engine DF58 close da792220. Built on F25 (8cff2716), which stays unchanged. Host: 4 vCPU Xeon @2.10GHz, 15 GiB, kernel 6.18.44, no PMU.
The validation families and the selection rule were frozen before any evaluation: code/frozen_validation.py (sha256 3e4e3b9d).

## Pareto assessment
Physical = pack allocation plus every other store file, plan-cache/ excluded (raw/costmap.tsv). Reads are genuine 4 KiB
range reads with p50/p90/p99 and file bytes per read from rchar, in three regimes:
- warm and fresh (dictionary cache dropped): 3 rounds × 2000 reads;
- cold: the page cache is dropped before every read, and the timing includes the manifest read: 3 rounds × 300 reads
  (raw/reads/cold.tsv).
- **P2 ZMF3 manifests:** strictly better on bytes, and every read stays exact (raw/zmf3/zmf3.tsv).
  - Gains: manifest bytes −31 to −39% on 10 families (coll −6%, binary −3 to −20%). Physical −1.0% to −6.3% with record groups
    (lodash −5.0, serdejson −4.4, cratesrc −4.3, pyreq −3.8, flask −2.6, coll −2.2) and −0.4% to −4.8% deep.
  - Neutral: 0.00 to −0.16% on binary families (wheelbin, caniuse, esbuild, pillow).
  - CPU: decode is 17–28% faster for small manifests and equal at 1000 chunks. Encode costs about +0.4 µs per
    small manifest, ×1.6 (raw/zmf3/zmf3bench.tsv).
  - Reads, cold: p50 0.93–1.05, p99 0.91–1.09, file bytes 0.97–1.00 (neutral).
  - Reads, warm and fresh: the ratios scatter from 0.78 to 1.29 with no consistent sign. They were taken while the full
    suite ran, so treat them as noise-bound.
- **P1 shared-fragment and exact-probe dictionaries:** fails the frozen rule.
  - Validation: median cold bytes 1.000, so clause a is not met. Only v-pako (−5.9% cold, −4.9% physical) and v-flask
    (−2.0%, −1.5%) move.
  - Dev: cold bytes −0.7% to −3.8%, and pyreq physical +0.9%.
  - CPU: cold-tier CPU is ×1.26 to ×3.04, which fails clause d. Validation read ratios stay at or below 1.02.
- **Record groups vs deep store:** physical −0.2% to −33% (gomod −33, pyreq −29, jquery −26). The read result depends on the regime:
  - Warm page cache (the losing regime): p50 is 2.1–3.3× slower on small-file families, fresh p99 up to ×1.67, and
    file bytes per read +13–67%.
  - Cold page cache: record groups win. p50 is 0.32–0.80× deep, p99 0.52–1.05×, and file bytes per read 0.28–0.73×
    on small-file families; esbuild is 1.05×.
- **Losing regimes, kept off:**
  - Manifest dictionaries lose everywhere except caniuse (−18%).
  - The J2 journal is about 3× the journal bytes (+18–22% physical).
  - plan-cache/ is 0.8–14× physical, outside the store's own bytes (raw/pc).

## Cost map (raw/costmap.tsv, costmap_deep.tsv)
- Physical over solid xz -9e: 1.13–1.14 for binary and large-file families, 1.55–3.11 for small-file families, 4.55 for xterm.
- On small-file families, per-version metadata (manifest, journal and bodies) is 41–49% of the gap to solid. That is why
  P2 is the lever. Root excess is 2–31%. Delta dominates jquery, esbuild and wheelbin.
- F25-I003 reconciled: the F25 component gain came mostly from charging the shared dictionary once. The engine keeps a
  second durability copy, which costs 1–5% of physical (jquery 354K engine vs 341K component; pyreq and cratesrc worse as a component).

## P2: ZMF3 (patches/F25B-P2-zmf3-manifests.patch)
- Format: ZMF3 is ZMF2 with header byte 5 marking which identity fields take a fixed-width form.
  - UUID: 16 bytes.
  - VersionID: omitted when it equals the UUID.
  - Content type: an index into a fixed, append-only table.
  - 32-hex ETag: 16 bytes.
  - UTC CreatedAt: 8-byte Unix nanoseconds.
  Everything else is byte-identical to ZMF2, including the digests, rows and chunk-list id.
- Canonical: a field takes its compact form exactly when it can, so each manifest has one encoding.
  The decoder refuses text that could have been compact, unknown bits, reserved bytes and out-of-range indexes.
- Opt-in and fenced:
  - Writing needs `ZEROS3_MANIFEST_FORMAT=zmf3` on a store that already writes binary manifests.
  - The first write raises the feature `manifestbin3`, so older builds refuse the store. Bundle import raises it too.
  - `clearNativeJournalMarkers` refuses once the feature is in use.
  - Readers need no opt-in, and ZMF2 and ZMF3 mix freely.
- Tests (zeros3_f25b_zmf3_test.go):
  - Round trip against ZMF2 over 20 edge manifests.
  - Refusals, every truncation, and every 1-bit and 0x80 flip.
  - A mixed ZMF2+ZMF3 store through copy, delete, prune, gc, tier move, cold repack and reopen without opt-in, with verify -deep.
  - Bundle export and import.
  - Fuzz FuzzF25BZMF3 (105 s in total): every accepted ZMF3 re-encodes to the same bytes.

## P1 (patches/F25B-P1-dict-selection.patch)
- Candidates: shared-fragment dictionaries, after RLZ-style construction (Hoobin et al. 2011) and the COVER dictionary
  builder (Liao et al. 2016).
- Method: gear CDC fragments that recur in 2 or more records, ranked by (records−1)×length, plus an exact probe for
  batches up to the probe size. DF33 candidates are pruned only against each other, so DF51's staged winner survives.
- Status: measured and tested (unit tests, a never-worse check, lifecycle, damage and 60 s of fuzz), but not recommended.

## Qualification
- Each patch applies alone to da792220 with `git apply`. Applied together they meet in one line, `rgProducerSource`;
  rerun with ZEROS3_PRODUCER_UPDATE=1 after applying both.
- Full suite on P1 (raw/fulltest_p1.log): 20 failures.
  - 11 build an old engine, which needs go1.27 (not installed here).
  - 6 fail the same way on the clean baseline (raw/fulltest_baseline_recheck.txt).
  - 3 DF45 failures were the stale producer table, now regenerated in both patches.
- Final suite on P1+P2 (raw/fulltest_final.log): 17 failures, all from the same two causes, and no new ones. A go1.27 build is still owed.
- The go1.27 build is now done (F25BX_GO127_ADDENDUM.md): every suite passes with go1.27.5, and all 12 older builds refuse a ZMF3 store without changing it.
- Perf-book practice applied: fixed seeds; repeated rounds with medians and p99, not means; benchmarks with -count 8 at
  -cpu 1 on a quiet machine; allocations reported; rchar for bytes, since there is no PMU for cycles.

## Reproduce
```
export GOTOOLCHAIN=local GOPROXY=off           # private go.mod `go 1.25` + code/uuid_standin.go.txt (see STATE.md)
git apply patches/F25B-P2-zmf3-manifests.patch && go test -run 'TestF25BZMF3|TestDF45' . && go test -run X -fuzz FuzzF25BZMF3 -fuzztime 60s .
go test -run X -bench BenchmarkF25BManifestDecode -benchmem -count 8 -cpu 1 .
go test -c -tags 'f25lab f25b' -o lab58z.test . && code/zmf3run.sh && code/zmf3reads.sh && code/coldreads.sh  # cold: root
python3 -I code/val_eval.py  # frozen rule over raw/sel, raw/val (P1)
```
