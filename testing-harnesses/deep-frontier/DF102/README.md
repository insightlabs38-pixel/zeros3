# DF102 · Compression encoder frontier (pair-4 contributor)

**Baseline:** `research/next` 5e63f63e392cd29ea519ed6fa4024cfd0423af98. **Candidate:** see STATE.md (`DF102_READY`).
**Engine change:** `pdEncoder.write` (records ≤ 4 KiB and `packPriceLen`) keeps the fixed-Huffman block whenever its stream is
not longer **in bytes** than the dynamic one (was: in bits). Stored lengths, prices, format and readers are unchanged.
Literature: RFC 1951 §3.2, zlib `algorithm.txt`, libdeflate, Go 1.27 `compress/flate` (fast L6), Zopfli, xz `lzma_encoder_optimum_normal.c`.

## Cost model (default maintenance pass, DF72/DF83 workloads; raw/prof-pass-baseline-top.txt, raw/prof-cold.txt)
- Hot pass: flate-6 is 38–45% of CPU on src/logs/bin, pdEncoder 11% (src) to 26% (json), readback inflate ~11%, SHA ~9%.
- Cold rebalance: the LZRC parse is 70–75%; `find` (chain walk, load latency) 33–41% cumulative, parser expansion ~35%,
  range coding ~8%, `lzrcWorthTrying` ~0.1%. Dictionary trials cost 9% (src) to 28% (bin) of cold CPU.

## Results
| item | verdict | evidence |
|---|---|---|
| D74-F fixed/dynamic choice | **adopted**: byte-tie rule | A dynamic block costs +1.0–1.6 µs decode per small record (json 0.61 vs 1.65 µs). Ties: json 1,046 of 24,063 coded records, src 41, mixed 55, held-out incl 15 / py 1; each saves 0.76–1.57 µs per decode. Stored bytes identical (pass json 9,845,274; src 23,685,928; mixed 58,075,120). raw/d74f-blockchoice.txt |
| D74-F positive threshold | not adopted | 1 byte-month ≈ 7 µs vCPU (EBS $0.08/GB-mo, $0.04/vCPU-h): a byte must be reread uncached ~7×/month to pay; hot rereads hit the DF83 decoded-chunk cache. |
| D74-E bucketed matcher (records > 4 KiB) | **negative** | Frozen rule (raw/frozen-encoder.txt; DF74's "dominates flate-6 on held-out"): no arm passes on any held-out family. Closest: bdm4 on incl 0.2184 vs 0.2187 at 1.40× CPU; bd4 −1.4..−2.0% bytes on incl/py/so (+0.4% on json) at 1.2–1.7× CPU; pd −1.5..−2.4% at 1.4–2.3×. raw/enc-frontier-heldout.jsonl |
| D76-S dictionary-seeded screen | not adopted | Dev (8 cold families incl. mixgz, mixrep, dictonly): 0 bytes changed. Held-out: −0.14% (held) / −0.015% (heldpng) for ~+1% cold CPU; not a frozen candidate. raw/d76s-screen-records.jsonl |
| Miller–Madow corrected screen | **rejected** | Failed frozen H1 on held-out: +564 B (held), +510 B (heldpng). raw/frozen-screen.txt |
| No screen | no | −0.22% bytes on held for +23% parse time. |
| D76-P parser/dict-trial economics | no change | Stage slack 64/128 cut bin CPU ~8% but mixgz +0.74% bytes (6,074,368 → 6,119,424). There is no archive/deep tier to carry a bt4 matcher. raw/dict-slack-dev.txt, code/dict-slack-probe.patch |
| D83 context-aware raw estimate | not built | No pack lies near the 0.25 admission bar: estimates 0.51–0.82 (actual 0.57–0.81); 1 tail false reject in big. raw/d83-oracle.jsonl |
| Heat map | not built | No evidence. The D74-F threshold is the only read-cost-sensitive choice, and ties need no heat. |

## Correctness
- `zeros3_df102_test.go` (normal suite, no skips): `TestDF102FixedBlockOnByteTie` checks 3,000 records with and without preset context. It forces fixed and dynamic with ±2^30 bias, checks block types, the shorter-or-tie choice, decode by both inflaters, the limit, and `packPriceLen` = stored length. It fails on the old bit rule (mutation checked).
- `FuzzDF102BlockChoice` ran 497k executions; `FuzzDF44PreparedDeflate` ran 171k. raw/fuzz.txt
- `TestDF102SmallRecordLifecycle` runs ingest, online maintenance, reopen, whole and range GETs and `Verify(true)`, and found both block types (1,105 fixed, 695 dynamic).
- Cross-build (raw/cross-build.txt): baseline and candidate read each other's stores (hot, cold and held-out) with equal object digests and a passing deep verify.
- Focused families (DF19/23/29/33/35/44–47/51/72/74/76/83/102, B5, XDelta, Pack, Repack, Verify, Layout, Codec, Preset, Compress,
  Maint): 241 tests, 206 pass, 35 env-gated skips (all in z4/t1/skip-policy.tsv), 0 fail (raw/focus.txt). No concurrency change, so no race run.
- Default pass, interleaved base/cand/base ×3 (raw/pass-ab.txt): identical bytes; pass CPU within the A/A spread (json base
  1,827–2,191 ms, cand 1,908–2,026; src base 3,024–3,280, cand 2,949–3,351).

## Producer identity and paths
- Changed: `zeros3.go` (`pdEncoder.fixedBias`, rule in `pdEncoder.write`, source map, `rgProducerSums`/`rgProducerSource`), `zeros3_df102_test.go` (new).
  Sums changed: 'C' → 9712333a…, 'O' and 'P' → 9a836d24…. Plan caches keyed by producer identity therefore invalidate once.
- Lab harness (tags `df102lab`, `df102xb`) is kept as `code/*.go.txt`; `code/repro.sh` rebuilds the stores and reruns every panel.
