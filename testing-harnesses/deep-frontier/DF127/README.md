# DF127: whole and large-range reads of reconstructed objects
Baseline research/next acf2bf82 (engine ced17be5). Integrator of DF126/DF127. Frozen combined engine blob ca0edac9.
No format, encoding, stored byte or request change: a store written by either engine reads the same in both.

## What reads repeated, and what changed (zeros3.go)
1. **Base pieces.** A target section draws on pieces all over its base. In program order a piece was decoded, evicted and
   decoded again (a 51 MB .node: 159 MB decoded), and a base that is itself a delta was entered once per ~40 byte COPY.
   Whole reads from 1 MiB and ranges above 1 MiB now run in 4 MiB windows ("long reads: window execution in base
   order"): programs decode in parallel, COPYs are grouped by base unit, each unit is fetched once and scattered. Pins,
   XD, ZW1, ZW2 and ZW3, and long bases of canonical bodies use it; other bodies are read through ReadAt as before.
2. **Sparse bases.** Of a delta base's unit that a window uses less than half of, only its 4 KiB blocks in use are made.
3. **DEFLATE replay** (canonical gzip/ZIP). 72-82% of the CPU was the 3-byte match search; blocks with a predicted header were
   decoded twice; every 27 KB unit re-indexed 32 KB. `repIRlongChains` finds the same candidates in the same order over
   4 and 8 byte hashes and carries them from unit to unit. The encoder keeps the old walk, whose work budget decides what
   is stored. ZIP entries leave as they are ready, long ones decode in parallel, first pieces are short.
4. **Other requests.** Helpers are never waited for, and long reads keep one core free while other requests arrive.

Verification is unchanged: pieces hashed whole, windowed frames read whole checked against their digest, whole reads end
with the object digest. As before, a base frame read in part is covered by its pieces' hashes, not by the frame digest.
Bounds: two windows per request, 64 MiB of windows process-wide above 1 MiB each, 256 Ki copy records, 4 MiB of kept units.

## Results (4 vCPU; same store for both engines; interleaved, 2-3 rounds; A/A 0.90-1.11x, one first-byte row 0.81x; raw/)
new/baseline: completion time, time to first byte, server CPU (geometric mean over objects); every body compared.

| second held-out set, default store (18 objects) | ms | first byte | CPU |
|---|---|---|---|
| whole, cold / first / warm | 0.81 / 0.85 / 0.82 | 0.92 / 0.96 / 0.95 | 0.89 / 0.90 / 0.90 |
| ranges of 2 MiB / 8 MiB | 0.81 / 0.73 | 0.98 / 0.97 | 0.96 / 1.02 |
| ranges of 64 KiB / 1 MiB (path unchanged) | 0.97 / 1.08 (A/A 1.02 / 1.08) | | 0.96 / 1.05 |

| canonical held-out bodies, first read | ms | first byte | CPU |
|---|---|---|---|
| monaco tgz (16 MB): 2.6 s to 2.2 s | 0.87 | 0.12 | 0.85 |
| pdfjs tgz | 0.66 | 0.23 | 0.77 |
| pillow / lxml wheels | 0.60 / 0.48 | 0.13 / 0.47 | 0.92 / 0.92 |

- Development set (34 objects, deeper graphs): warm 0.61x, slowest object 1086 to 312 ms, 4 readers 208 to 377 MB/s.
  With 4 readers the second set is level: its A/A spread (844-1170 MB/s) is wider than any difference.
- **The first held-out run failed.** On a 100 MB ELF whose base is a delta the engine then frozen used 2.5x the CPU and halved
  4-reader throughput. Change 2 is the fix: 8.4 s on the baseline, 2.7 s now, CPU 0.95x (raw/holdout1.txt). That set became
  development data; the second set was fixed in corpora.tsv before its fetch, and its result changed nothing.
- **Small requests during whole reads** (4 KiB, 50/s): on the second set p50 1.17 to 1.34 ms, p99 5.1 to 5.9 (A/A 5.7) with
  one reader, level with two. On the heavier development set, where whole reads run 2x faster, p99 rises from 4-6 to 7-8 ms
  with one reader and from 8 to 12-14 with two; without change 4 it was 11-12 and 13-16.
- **Peak memory** rises: 125 to 159 MB warm, 134 to 183 with 4 readers; dev 197 to 211 and 237 to 265.

## Why VersityGW leads 1 MiB GETs (DF125: ~2200/s against 1711-1738)
Plain CDC content, no reconstruction. In a profile 52% of the server's ~860 us per GET is SHA-256 of the chunks, then the
socket write (~270 us) and pread (~85). DF125 measured 1170-1220 us of server CPU per GET against 336. VersityGW does not
verify what it reads. Without a weaker read check there is nothing of that size to win here; nothing was changed.

## Read-cost signal for DF129 and DF131 (raw/readcost.txt, code/costfit.py)
CPU ms of a first whole read = **1.0 per MB returned + 1.5 per MB of raw or 3.9 per MB of DEFLATE base pieces decoded + 66 per MB
of stored programs decoded**. Fitted on dev; on both other sets the median error is 2% and 11%, all reads within 0.66-1.8x.
- Programs dominate: 1 MB of them costs as much as 17 MB of DEFLATE pieces. Depth costs when a deep program is decoded again:
  the ELF at depth 2 decodes 80 MB of programs for 35 MB stored, because its COPYs touch most of the base in every window.
  So price "base spread" (distinct base blocks per 4 MiB of target) as well as depth; TestDF127Sparse of the lab prints it.
- A canonical body costs its plaintext: about 65 ms per MB of plaintext replayed (90 before; echarts, 59 MB of plaintext).
- Counters: `authReadStats` pieceBytes, progBytes, windowBytes (lab test TestDF127Cost). The planner's replay price is now
  conservative; it was not changed. LZRC pins did not occur, so their weight is unknown.

## Tried and not kept
Windows of 8 and 16 MiB (no faster, 360 MB peak), a pool for copy records (memory only), chains of 5, 4+6 and 4+6+8 bytes (slower
than 4+8), a core always left free (19% less whole-read throughput), arrival gaps as the sign of other requests (hit sequential clients).

## Limits
One host, one file system, 18 + 31 + 34 objects. Canonical stores come from the optional strong profile, not from default online
maintenance. Whole reads below 1 MiB and small ranges take the old path. Program decoding is still repeated when a deep program
exceeds the 16 MiB program cache. ZN7 bodies gain only the overlap of DF125. With all cores busy the gain shrinks to the CPU
saved: 4 readers of canonical bodies 1.0-1.4x. The second set's histories are shallow; the deep case is the ELF above.

## Tests and commands
- zeros3_df127_test.go (6 tests: every frame mode and depth to 4, abandoned and damaged reads, exact search equivalence, sparse
  units, replay in batches with damaged units), normal and retire-all; race on these, DF125 overlap, concurrent ranges and
  DF126. DF30/96/106/107/110/112-115/117/125, codec and TestAuth suites normally; DF36/42/70/74/79/82/84/94 only on the
  first checkpoint 18e603ae and in the final gate.
- `code/fetch127.py corpora.tsv SET OUT`; store by DF125's s3panel (life lane, online); `code/rdbench` (A/B, header comment),
  `code/score.py FILE base new aa`. code/zeros3_df127lab_test.go.txt goes to the root as a _test.go, tag df127lab.
- DF126 is merged as delivered, then one test changed (below); its README has two corrections requested by the owner.

## Final gates on the combined tree ff51aaf9 (one run each, raw/gate/)
- `scripts/validate.sh fast`: **pass**, 2187 pass, 292 skip, 0 fail (191 s).
- `scripts/validate.sh authority`: **exit 1, not a clean pass** (972 s). No test failed: retire-all lane 2444 pass, 0 fail; native lane
  114 pass, 0 fail. The strict lane refused one skip outside its policy: DF126's TestDF126ImportReplyLost skipped itself under
  the hook. It now runs there from a CDC store (g1CDCSpecific) and passes 3 of 3 in both modes. The gate was not repeated.
  The engine is the one the gates ran; that line of zeros3_df126_test.go is the only code changed since.
