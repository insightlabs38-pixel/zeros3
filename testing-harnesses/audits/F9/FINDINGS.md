# F9 findings (detail)

Source pin for every finding: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close; engine identical to DF26
tested `a477f50`). Provisional triage of `research/next` `f3151e1` (DF27 active, not a baseline): its zeros3.go
diff from the pin touches none of the code below (LZRC, XD frames, windowed codec, canonical planning, plan
caches), so every finding still applies there. Go 1.27.0, linux/amd64, 4 vCPU Xeon 2.1 GHz, ext4, one shared
container (Go and Python jobs overlapped; timings co-located, indicative only). Evidence classes: **R** reproduced real engine
behaviour (CLI or lane harness on disposable stores), **M** measured with engine code in an audit harness, **O**
reference or oracle (Python stdlib zlib/liblzma, never engine runtime), **S** source inspection. Bytes are
absolute. Line numbers are approximate positions in the pinned zeros3.go.

## F9-001 · CONFIRMED (M, O) · LOW · DF23's headline gain is partly Go DEFLATE's own deficit

- Claim: "LZRC −12.9% vs DEFLATE-6" measures a new codec. Matched panel (11 objects, 84.34 MB), the same 64 KiB
  fixed blocks and the same min(coded, raw) rule for every codec (raw/table_a.tsv): Go DEFLATE-6 47,844,718;
  zlib-6 45,750,654; LZRC 40,150,492; LZMA-6 39,658,361 B. Go `compress/flate` level 6 is 4.6% larger than zlib-6
  and barely shrinks the bert-tiny weights (17.72 vs 16.42 MB).
- 2.09 MB of the 7.69 MB LZRC-vs-Go-DEFLATE gap (27%) is the DEFLATE implementation. Against zlib-6 LZRC saves
  12.2% here. zlib-6 and LZMA-6 cells equal DF23's receipts byte for byte on all 7 shared objects, so DF23's
  zstd-19/Brotli-11 rows are reused: on those 7, LZRC 30.58 MB, zstd-19 32.64, Brotli-11 30.28, LZMA-6 30.16.
- The engine's other DEFLATE users (hot records, XD frames, windowed segments) carry the same deficit; the
  standard-library-only rule excludes zlib itself. DF19's exact inflater speeds reads, not ratio.
- Action (DF29 reporting rule): state codec gains against matched zlib-6 absolute bytes. No code change.

## F9-002 · CONFIRMED (M, O) · LOW · LZRC trails liblzma at identical search settings; cause open

- liblzma raw LZMA1 lc3/lp0/pb2 at LZRC's match-finder settings (hc4, depth 16, nice 48), same blocks
  (raw/lzma_probe.jsonl): LZRC is 0.3–0.8% larger on source, archive, JSON and executables and 5.0% larger on
  SQLite pages (northwind 7,284,444 vs 6,938,032 B; ~9% on 362 of 377 blocks). Panel total +1.24% vs LZMA-6.
- Deeper LZRC search (depth 256, nice 273) recovers 0.12% and makes northwind worse. Two encoder-only hypotheses
  were prototyped in a detached worktree and **falsified** (code/experiments/, raw/codec_lr0.jsonl,
  raw/codec_price256.jsonl): an LZMA-style literal+rep0 parse step (+0.01% panel, northwind +0.19%) and price
  refresh every 256 B instead of 2048 B (northwind +0.34%). Every prototype block decoded exactly with the
  unchanged decoder.
- Action (DF30, low): compare LZRC's operation mix with liblzma's on SQLite pages. Falsifier: no parse change moves
  northwind ≥1% toward 6.94 MB.

## F9-003 · CONFIRMED (R, M) · LOW · XD frame programs are entropy-coded only by DEFLATE-6

- S: `xdFramePayload`/`xdDeflate` (~73948, ~74553) code each 128 KiB frame program (op stream, split literals,
  DF25 residual section) with Go DEFLATE-6 or store it; there is no LZRC frame mode. Windowed segments use
  DEFLATE too (`dwDcore_packProgram`, ~98655).
- R/M: DF25 lanes rebuilt and cold-recoded with DF25's own scripts; each delta was decoded and its shipped frame
  programs re-coded frame by frame (code/zeros3_f9_delta_test.go). Residual-lane delta bytes today → with
  frame-local LZRC (frames stay independently decodable): yq 2,707,133 → 2,210,702 (−18.3%); TypeScript JS
  109,615 → 100,217 (−8.6%); caniuse JSON 167,776 → 159,161 (−5.1%); mime-db 529 → 525. Whole cold store: yq
  −7.8%, TypeScript −0.5%, caniuse −1.6%. Exact-only yq deltas 4,508,701 → 3,517,475 (−22%).
- Cost: LZRC decodes at 37–50 MB/s here vs DF19's exact inflater 220–740 MB/s (co-located), so cold replay of
  a delta gets slower; a new frame mode bit needs an xd version fence and old-reader refusal.
- Action (DF29, rank 1 for executables): per-frame min(DEFLATE, LZRC) frame mode. Falsifier status: on caniuse
  the gain is 5.1% of delta bytes, at the 5% line; grep/sed and BusyBox families NOT RUN (egress). Reject if
  cold replay misses the tier's min_replay_mib_s.

## F9-004 · CONFIRMED (R, O) · LOW · family gaps to the LZMA oracle decomposed; xz is not realizable

- The same LZMA coder on the engine's own graph (pin solid LZMA2-9e plus conditional LZMA of each delta given its
  bases) gives yq 5,252,321 B, equal to DF25's xz concat (5.23 MB). Base choice is not the gap (F9-012).
- Gaps, engine cold store vs that oracle (raw/delta_*, raw/delta_oracle_*, raw/cold_*):

| Family | Engine | Oracle | Pin restarts/coder | Delta coder | Frame locality | Parse vs conditional | Overhead |
|---|---:|---:|---:|---:|---:|---:|---:|
| yq | 6,377,472 | 5,252,321 | 369,740 | 563,737 | 73,759 | −1,818 | 119,733 |
| TypeScript JS | 1,740,800 | 1,163,224 | 416,697 | 10,760 | 19,379 | 31,906 | 98,834 |
| caniuse JSON | 544,768 | 257,211 | 136,250 | 11,372 | 52,169 | 27,973 | 59,793 |

  Delta coder = frame DEFLATE → frame LZRC plus record-level LZRC → LZMA on the joined programs; frame locality
  = frame-local → record-level LZRC; overhead includes XD headers, record metadata, bodies and 4 KiB allocation.
- The xz figure is one solid stream (no independent object or range read). With today's pins and frame-local
  LZRC frames the realizable yq store is ≈5.88 MB.

## F9-005 · CONFIRMED (S, M) · LOW · objects above 32 MiB get none of DF25's residual gain

- S: the windowed single-base codec (`authWindowMin` 32 MiB, ZW1/ZW2, `dwDcore_buildFrameProgram` ~98634) has
  exact copies with absolute offsets and inline literals only: no residual or shift-relative copies, DEFLATE-coded
  128 KiB segments. DF25 already lists the limitation; this quantifies it.
- M: on the engine's three yq pairs the windowed encoder writes 5,727,245 B vs XD residual 2,707,133 and XD exact
  4,508,701 (raw/wpair_yq.jsonl). Forcing the threshold to 1 MiB in the DF25 lane harness
  (code/zeros3_f9_window_test.go) gives a 9.18 MB cold store vs 6.38 (raw/yq_cold_win.txt).
- Limit: yq is below the threshold, and real >32 MiB bases use a sparser anchor stride, so the true penalty is
  probably larger. No authentic >32 MiB family was run.
- Action (DF29/30): residual copies and an LZRC segment mode in a new windowed record version. Falsifier: an
  authentic >32 MiB family where windowed exact is already within 10% of the conditional LZMA oracle.

## F9-006 · CONFIRMED (R, S) · MEDIUM · canonical .tgz analysis is redone on every planning pass

- S: `generate` and `pairOpts` (~86197, ~86698) exclude `nd.canon` and deep nodes from the DF24 feature and option
  caches; `canonOpts` (~90873) runs `repConstructCanon` for every container on every pass. `RetainCanonicalPlans`
  (default off) keeps at most 4 MiB within one apply call.
- R (raw/canon_ts-tgz.jsonl; 4 TypeScript .tgz, 17.06 MB wire): structural archive plans 9.68 MB (−43%). Plan pass
  1: 23.1 s CPU (9.5 s wall), 92.7 MB written; plan pass 2 on the same store: 23.0 s, 92.2 MB, no reuse. Apply
  pass: 43.5 s CPU, 186.5 MB written (DF25: ~180 MB). Default archive policy: 0.31 s first pass, 0.045 s cached,
  so a repeated structural pass costs ~75× the first default pass and ~510× the cached one.
- Action (DF29, rank 2): cache the canonical recipe (container SHA + codec parameters → stream SHA, root and closure
  chunk list) in the plan cache; hash-only reconstruction during plan passes; cheap header admission. Falsifier:
  if the proof must re-decode anyway, the saving shrinks to candidate analysis (9.2–9.4 s of 23 s).

## F9-007 · DISPROVEN (O) · LOW · a semi-static literal model is not a material lever

- On DF23's attributed parses (raw/entropy_headroom.tsv) a static order-0/1 literal model gains at most 0.1–3.6%
  of LZRC bytes before any table cost (logs 5.1% on 2 KB-scale objects, where a table costs more), negative on
  SQLite. Retained as a negative.

## F9-008 · CONFIRMED (R, M, O) · LOW · block restarts are the largest coder-side gap

- Same coder, whole object vs independent blocks (raw/table_a.json, raw/codec_go_256k.jsonl, 8 compressible
  objects, 59.87 MB): LZRC 17,059,374 B at 64 KiB, 15,644,605 at 256 KiB, 14,445,282 whole. 256 KiB blocks
  recover 54% of the restart loss. CDC geometry adds 0.32 MB and the codec-6 table and 1/16 rule 0.11 MB over
  fixed blocks on the panel; the DEFLATE-wins fallback never fires at 64 KiB here.
- R: the engine already primes cold records with a pack dictionary, which recovers part of this (TypeScript pin
  1,533,506 stored vs 1,688,945 unprimed). Real cold recodes at other block sizes (raw/cold_rb.txt), residual
  archive lane: yq 6.46 / 6.38 / 6.32 MB at 32 / 64 / 128 KiB; TypeScript 1.79 / 1.74 / 1.70; caniuse 0.586 /
  0.545 / 0.520. 128 KiB is the format's ceiling (`-record-blocks` 4–128); 256 KiB needs a format change.
- Action (DF30): 128 KiB cold records for objects read whole, priced against 4 KiB reads that decode up to 2×
  more. Falsifier: the tier's 4 KiB amplification limit or cold whole-read latency regress past its budget.

## F9-009 · CONFIRMED (M) · LOW · residuals stay worthwhile under a stronger frame coder

- yq deltas with frame-local LZRC: exact 3,517,475 vs residual 2,210,702 B (−37%); with DEFLATE 4,508,701 vs
  2,707,133 (−40%). DF25's residual copies remain useful if F9-003 lands.

## F9-010 · CONFIRMED (M) · LOW · frame-local program coding loses context on small, spread changes

- Coding the same shipped programs with one LZRC context per record instead of one per 128 KiB frame
  (rec_lzrc_prog): caniuse 158,324 → 106,155 B (−33%), TypeScript 99,062 → 79,683 (−20%), yq 2,209,209 →
  2,135,450 (−3%). Record-level coding is a bound: it is not independently decodable per frame.
- Candidate (DF30, conjecture, untested): a small per-record shared program dictionary or model state that every
  frame primes from, so frames stay independent. Falsifier: a dictionary built only from the record recovers
  under a third of the gap.

## F9-011 · CONFIRMED (O) · LOW · XD's program representation trails a conditional LZ oracle on JS and JSON

- LZMA-9e over the joined shipped programs vs conditional LZMA of the target given its bases: caniuse 103,398 vs
  75,425 B (+37%), TypeScript 78,321 vs 46,415 (+69%), yq 2,068,144 vs 2,069,962 (equal). On text families the
  parse itself (copy addressing, literal splitting), not only the entropy stage, carries ~28–32 KB per family.
- Mechanism (conjecture): absolute or shift-relative copy addresses where LZ codes repeat distances. Action
  (DF30, low): measure copy-address entropy per frame before any format work.

## F9-012 · DISPROVEN (R, O) · LOW · base nomination and complementary bases as the yq gap

- The engine's chosen graph, coded by the same LZMA coder as xz, matches the xz concat within 0.02 MB, so better
  base choice or a second (complementary) base cannot close the yq gap. Not tested on families where the
  engine picks multi-base records.

## F9-013 · CONFIRMED (R, M, S) · LOW · hard negatives on compressed and random data are already cheap

- No codec or delta lever: ripgrep .tar.gz LZRC 1.5% (the 1/16 rule stores most of it raw), random 0, bert-tiny
  7.6%. `lzrcWorthTrying` (~12012) skips the parse above 7.9 bits/byte. DF25's receipts (tested `8356c54`,
  historical) show nomination on random, .tar.xz and .tgz families making 0 trial encodes in 0.1–0.19 s per
  12.6 MB. On yq, 27 trial encodes for 3 applied deltas take 4.8 s of an 11.5 s pass: alternatives, not false
  positives. Bounded-search sweeps NOT RUN.

## Not run (with reasons)

- grep/sed tar and BusyBox families: ftp.gnu.org and busybox.net refused by egress policy (403, not retried).
- zstd and Brotli on new objects: bindings not installed (an install that needs the owner's yes); DF23 rows reused.
- Authentic >32 MiB families, mismatch-tolerant or stride oracles beyond LZMA's conditional coder, bounded
  nomination search sweeps, cold read latency and decoder memory under load, multi-base families, full root
  suite. No production patch: every lever above changes the stored format.
