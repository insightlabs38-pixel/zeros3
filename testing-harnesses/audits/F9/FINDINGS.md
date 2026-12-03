# F9 findings (detail)

Source pin for every finding: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close; engine identical to DF26 tested
`a477f50`). Go 1.27.0, linux/amd64, ext4, one shared container (timings co-located, indicative only). Evidence
classes: **R** reproduced real engine behaviour, **M** measured with engine code in a harness, **O** reference or
oracle (Python stdlib zlib/liblzma, not engine runtime), **S** source inspection. Bytes are absolute.

## F9-001 · CONFIRMED (M, O) · LOW · DF23 headline gain is partly Go DEFLATE's own deficit

- Claim checked: "LZRC −12.9% vs DEFLATE-6" measures a new codec. Matched panel, same 64 KiB fixed blocks, same
  min(coded, raw) rule for every codec (raw/table_a.tsv): Go DEFLATE-6 47,844,718; zlib-6 45,750,654; LZRC
  40,150,492; LZMA-6 39,658,361 B (84.3 MB logical, 11 objects). Go `compress/flate` level 6 is 4.6% larger than
  zlib-6; on bert-tiny it barely shrinks the weights (17.72 vs zlib 16.42 MB).
- 2.09 MB of the 7.69 MB LZRC-vs-Go-DEFLATE gap (27%) is the DEFLATE implementation, not LZRC. Against zlib-6 LZRC
  saves 12.2% here. zlib-6 and LZMA-6 receipts equal DF23's byte for byte on all 7 shared objects, so DF23's
  zstd-19/Brotli-11 rows are reused: on those 7, LZRC 30.58 MB vs zstd-19 32.64, Brotli-11 30.28, LZMA-6 30.16.
- The engine's other DEFLATE users (hot records, XD frames, windowed segments) carry the same deficit; the
  standard-library-only constraint rules out zlib itself.
- Action: report codec gains against matched zlib-6 absolute bytes (DF29 reporting rule). No code change.

## F9-002 · CONFIRMED (M, O) · LOW · LZRC trails liblzma at identical search settings; cause open

- liblzma raw LZMA1 lc3/lp0/pb2 with LZRC's match finder settings (hc4, depth 16, nice 48), same blocks
  (raw/lzma_probe.jsonl): LZRC is 0.3–0.8% larger on source, archive, JSON and executables and 5.0% larger on
  SQLite pages (northwind 7.28 vs 6.94 MB, uniform ~9% on 362 of 377 blocks). Panel total +1.24% vs LZMA-6.
- Deeper LZRC search (depth 256, nice 273) recovers 0.12% and makes northwind worse. Two encoder-only hypotheses
  were prototyped in a detached worktree and **falsified** (code/experiments/, raw/codec_lr0.jsonl,
  raw/codec_price256.jsonl): an LZMA-style literal+rep0 parse step (+0.01% panel, northwind +0.19%) and length/
  distance price refresh every 256 B instead of 2048 B (northwind +0.34%). Every prototype block decoded exactly
  with the unchanged decoder.
- Action (DF30, low priority): instrument the parse on SQLite pages against liblzma's operation mix. Falsifier:
  if a parse change cannot move northwind ≥1% toward 6.94 MB, drop it.

## F9-003 · CONFIRMED (R, M) · MEDIUM · XD frame programs are entropy-coded only by DEFLATE-6

- S: `xdFramePayload`/`xdDeflate` (zeros3.go ~73948, 74553) code each 128 KiB frame program (op stream, split
  literals, DF25 residual section) with Go DEFLATE-6 or store it; no LZRC frame mode exists. Windowed segments use
  DEFLATE too (`dwDcore_packProgram`, ~98655).
- R/M: the DF25 yq lanes were rebuilt and cold-recoded exactly as DF25 reports (raw/yq_cold.txt: CDC 12.96, exact
  8.18, residual 6.38 MB). Each delta was decoded and its own shipped frame programs re-coded
  (code/zeros3_f9_delta_test.go, raw/delta_yq_*.jsonl): residual-lane deltas 2,707,133 B today vs 2,210,702 B with
  frame-local LZRC and no dictionary (−18.3%, store ≈5.88 MB, −7.8%); exact-lane deltas 4,508,701 vs 3,515,918 B
  (−22%). TypeScript JS deltas 109,615 vs 99,062 B. Frames stay independently decodable.
- Cost: LZRC decodes at 37–50 MB/s here vs Go DEFLATE 220–740 MB/s (co-located); delta replay of a cold object
  gets slower. Format change: a new frame mode bit behind an xd version fence; old readers must refuse.
- Action (DF29, rank 1): per-frame min(DEFLATE, LZRC) frame mode. Falsifier: on grep/sed tar, caniuse and BusyBox
  families (NOT RUN here, egress) the gain is under 5% of delta bytes, or cold replay misses the tier's
  min_replay_mib_s.

## F9-004 · CONFIRMED (R, O) · LOW · yq 6.38 vs xz 5.23 MB decomposed; xz is not realizable

- The same LZMA2-9e coder on the engine's own graph (pin yq-4.44.5 solid 3,182,359; conditional deltas
  1,116,784 + 383,616 + 569,562) gives 5,252,321 B, equal to DF25's xz concat (5.23 MB): base choice and
  nomination are not the gap (≤0.02 MB), and complementary bases have nothing left to win on yq.
- Engine 6,377,472 B = pin 3,552,099 (64 KiB restartable LZRC records) + deltas 2,707,133 + store overhead 118,240.
  Gap 1.13 MB: pin restarts and block coding 0.37; delta entropy stage (DEFLATE vs frame-local LZRC) 0.50; frame
  locality and LZRC vs LZMA on programs 0.14; overhead 0.12.
- The residual parse is not the gap: LZMA-9e over the joined shipped programs is 2,068,144 B vs the conditional
  oracle's 2,069,962 B (raw/delta_oracle_yq_def-archive.jsonl).
- xz's 5.23 MB is one solid stream (no independent object or range read). Realizable bound with today's pins and
  frame-local LZRC frames ≈5.88 MB.
- TypeScript JS (raw/cold_tsjs.txt, delta_*tsjs*): 1.74 vs 1.16 MB; 0.42 MB of the 0.58 MB gap is the pin's block
  restarts (stored 1,533,506 vs solid 1,116,809), deltas 0.06, overhead 0.10.

## F9-005 · CONFIRMED (S, M) · MEDIUM · objects above 32 MiB get none of DF25's residual gain

- S: the windowed single-base codec (`authWindowMin` 32 MiB, ZW1/ZW2, `dwDcore_buildFrameProgram` ~98634) has
  exact copies with absolute offsets and inline literals only; no residual (tag 3) or shift-relative copies, and
  DEFLATE-coded 128 KiB segments.
- M: on the engine's three yq pairs the windowed encoder writes 5,727,245 B vs XD residual 2,707,133 and XD exact
  4,508,701 (raw/wpair_yq.jsonl). Forcing the threshold to 1 MiB in the DF25 lane harness
  (code/zeros3_f9_window_test.go) gives a 9.18 MB cold store vs 6.38 (raw/yq_cold_win.txt; one object stayed CDC).
- Limit: yq is under the threshold; real >32 MiB bases use a sparser 1 KiB anchor stride, so the true windowed
  penalty is likely larger. No authentic >32 MiB family was run.
- Action (DF29/30): residual copies and an LZRC segment mode in a ZW3 record. Falsifier: an authentic >32 MiB
  family (large Go/Rust binary or model export) where windowed exact is already within 10% of the LZMA
  conditional oracle.

## F9-006 · CONFIRMED (R, S) · MEDIUM · canonical .tgz analysis is redone on every planning pass

- S: `generate` and `pairOpts` (~86197, ~86698) exclude `nd.canon` and deep nodes from the DF24 feature and option
  caches; `canonOpts` (~90873) runs `repConstructCanon` for every container on every pass. `RetainCanonicalPlans`
  (default off) keeps at most 4 MiB within one apply call.
- R (raw/canon_ts-tgz.jsonl, code/zeros3_f9_canon_test.go; 4 TypeScript .tgz, 17.06 MB wire): structural archive
  plans 9.68 MB (−43%). Plan pass 1: 23.1 s CPU, 92.7 MB written; plan pass 2 on the same store: 23.0 s, 92.2 MB
  (canonical seconds 6.5 → 6.6; no reuse). Apply pass: 43.5 s CPU, 186.5 MB written. Default archive policy: 0.31 s
  first pass, 0.045 s cached. A repeated structural pass costs ~500× the cached default pass.
- Action (DF29, rank 2): cache the canonical recipe (container SHA + codec parameters → stream SHA, root, closure
  chunk list) in the plan cache; hash-only reconstruction during plan passes; cheap header admission. Falsifier:
  if the proof step must re-decode anyway, savings shrink to candidate analysis (9.2–9.4 s of the 23 s).

## F9-007 · DISPROVEN (O) · LOW · a semi-static literal model is not a material lever

- Claim: replacing adaptive literal coding with a two-pass (static order-0/1) model would gain materially. On DF23's
  attributed parses (raw/entropy_headroom.tsv) the upper bound before any table cost is 0.1–3.6% of LZRC bytes
  (logs 5.1%, 2 KB objects where a table costs more than it saves), negative on SQLite. Retain as a negative.

## F9-008 · CONFIRMED (M, O) · LOW · block restarts are the largest coder-side gap

- Same coder, whole object vs independent 64 KiB blocks (raw/table_a.json): LZRC loses 8–37% on compressible
  objects (caniuse 37%, SQLite source 20%, northwind 17%, yq 8%); excluding random and bert 19.55 vs 16.95 MB
  (13.3%). It dominates the remaining family gaps (yq pin 0.37 MB, TypeScript pin 0.42 MB).
- CDC geometry costs +0.32 MB and the codec-6 record table and 1/16 rule +0.11 MB over fixed blocks (panel). The
  DEFLATE-wins fallback never wins at 64 KiB blocks here.
- 256 KiB blocks: see README (raw/codec_go_256k.jsonl). Action (DF30): a larger block for whole-read cold
  archive records, priced against 4 KiB read amplification. Falsifier: tier read-amplification limits.

## F9-009 · CONFIRMED (M) · LOW · residuals stay worthwhile under a stronger frame coder

- With frame-local LZRC, yq exact deltas 3.52 MB vs residual 2.21 MB (−37%); with DEFLATE 4.51 vs 2.71 (−40%).
  DF25's residual copies remain useful if F9-003 lands.

## Not run (with reasons)

- grep/sed tar, BusyBox, caniuse version families: ftp.gnu.org and busybox.net refused by egress policy (403, not
  retried); caniuse versions not fetched. False-positive nomination cost and bounded-search sweeps, mismatch-
  tolerant stride oracles beyond LZMA's conditional coder, cold read latency and decoder memory, authentic
  >32 MiB families, zstd/Brotli on new objects (bindings not installed: install needs the owner's yes).
