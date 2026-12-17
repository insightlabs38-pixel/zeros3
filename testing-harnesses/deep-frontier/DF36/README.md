# DF36 · Read path, locator and remote access efficiency

**Verdict: DF36_PARTIAL.** One read path had a large, fixable cost: contents that `authority optimize` rewrote.
DF36 removes most of it (warm 4 KiB range CPU -64%, allocation -90% on dev). On the frozen holdout this held for one
of the two authority-served families (h-ver -87% CPU) but not the other (h-bin, whose XD delta frames are re-decoded
on every request), and the signed-panel rule failed as written for a reason traced to run order after the holdout. Ordinary CDC, cold and remote reads were already
close to their floor on this host. Four Dot patches are adopted (two MEDIUM correctness fixes), plus a pre-existing data race fixed.

## What the read path costs (DF35 engine; raw/attribution.txt, raw/screen-dev-incumbent.jsonl)
- Small signed requests (npmA, 2,489 objects): 150-500 us of in-process CPU each, but the engine handler is only
  12-30% of it (SigV4 about half of that). The rest is net/http, the client and GC.
- Warm 4 KiB range, engine only: CDC 15-20 us and ~10 KB; **authority-served 110-180 us and 313 KB / 186 allocations**.
  A 256 KiB piece buffer for any request, a second copy of the first piece and a second record load/parse.
- Cold whole reads: 94% LZRC decode (45-90 MB/s per core). Already a branchless coder. Dot's overlap-copy
  patches (MA5-003, MA6-002) were neutral on authentic data (raw/copy-ab.txt).
- Remote (20 ms, 200 Mbit/s): sparse 4 KiB reads fetch 1.0-1.1x the bytes asked for, clustered reads 0.5x,
  9 MB whole reads use 7 GETs. DF23's overfetch regressions do not reproduce on DF33-35 formats. Nothing to fix.

## Engine changes (final `zeros3.go` sha256 4d74a3a6..., commits 4d3df7a5 and 575197e0)
1. Authority reader: the piece buffer is sized to the request, the first piece is not copied again, and the
   request's own record is reused by its context instead of being loaded and parsed twice (`authCtx.topRec`).
2. Dot MA1-001: digest hex decode without allocation (every internal/history read and manifest-cache miss).
   Error text is unchanged (differential test and fuzz).
3. Dot MA30-001 (MEDIUM): a verified chunk served from the request's last/prefetch cache is refused when the
   asking descriptor declares another length. Dot MA30-002 (MEDIUM): prefetch replacements are charged by net bytes.
4. Dot MA3-001: persisted locator runs reuse the fingerprint span (exact; only matters above 2^20 records).
5. Race fix (pre-existing, found by DF36's race lane): `authLoad` read the group log's `last` without its lock
   while a reload reset it (`agHasGroups`).
No format, journal, authority, remote-contract or default-policy change.

## Results (medians; raw/dev-engine-ab.txt, raw/hold-engine-ab.txt, raw/holdout-rules.txt)
| warm read, engine only | incumbent CPU / alloc | DF36 CPU / alloc |
|---|---:|---:|
| dev ts-js opt 4 KiB / 64 KiB | 142 us 313 KB / 168 us 373 KB | 44 us 31 KB / 78 us 91 KB |
| dev esb-elf opt 4 KiB / 64 KiB | 137 us 315 KB / 164 us 374 KB | 51 us 32 KB / 90 us 92 KB |
| holdout h-ver opt 4 KiB / 64 KiB / whole | 320 / 417 / 1,943 us | 41 / 160 / 1,512 us |
| holdout h-src opt 4 KiB / 64 KiB | 22 us 16 KB / 27 us 19 KB | 8 us 2 KB / 13 us 5 KB |
| holdout h-bin opt 4 KiB (XD frames) | 282 us 459 KB | 277 us 362 KB |
| non-authority cells (hot/cold, dev + holdout, 52 cells) | sum of medians 1.00 | 0.998x; allocations per read equal or lower (ts-js hot 110 -> 10) |
Signed holdout (h-ver opt): warm 4 KiB range 456 -> 159 us of request CPU. Remote GETs and bytes identical everywhere.

## Frozen holdout rules (FROZEN.md)
R1 exactness PASS (every read SHA-256 checked, `verify -deep` on 28 lanes). R2 FAIL (h-bin). R3 FAIL as written on
8 cells, all 1-6 us reads or 40-read whole cells; aggregate 0.934x. R4 FAIL as written (summed range CPU
1.06-1.09x). After the holdout, labeled: rerunning the worst cells in both orders showed whichever engine runs
second in a pair is slower (raw/posthold-order-*.jsonl). The gap follows run order, not the engine.

## Not done (IDEAS.md)
I0 shared decoded-frame cache for XD delta bodies (the h-bin cost: 55% of CPU re-decodes a frame per request),
I1 verified authority-record cache, I2 history base reuse (Duet D7), I3 SigV4 key cache, I4 authenticated prefix
fetch (Duet D10, low value at today's 1.0x sparse overfetch), I5 LZRC decode, I6 Dot MA2/MA3-002 open scans.
F8-002 (store-copy retention) is untouched and still needs an owner decision.

## Qualification (raw/qualification.txt)
Final identity 575197e0. Strict root suite PASS: 2,174 tests, 1,930 pass, 244 policy skips, 0 failing, no
acknowledgement; +6 DF36 tests vs DF35, none removed, no PASS->SKIP; costs and baseline refreshed. Targeted race
(DF36, Auth, Rep, DF19/21/22/23/29/35, Loc): 430 tests, 0 failing. Fuzz: two targets, 105-319 k execs. Mutants 4/4.
Reproducible standard-library build; the DF35 binary deep-verifies DF36 stores. Authority gate not run (no selection
or publication change). Limits: one 4-vCPU host, in-process client, simulated WAN, no real provider, no power loss.

## Handoff to DF37
Measured cost calibration: CDC warm range ~15-20 us; authority range ~40-50 us (pin/delta), ~280 us (XD frames);
cold whole read 11-22 ms of CPU per MB (LZRC decode). Remote sparse reads cost about one RTT and ~1x bytes. Caches: chunk,
manifest (30 s revalidation), request-local authority pieces/frames; any new shared frame cache must stay a
serving cache, never publication proof. No index format or placement-generation change in DF36.
