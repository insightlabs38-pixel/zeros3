# DF135: a static-entropy coder between DEFLATE and LZRC
Baseline research/next 7d140c33 (engine ed6336f9). Integrator of DF132-DF135 (integration and gates: last sections). Own engine: freeze 2, commit fed96267,
blob a322e19b. MB = 10^6 bytes. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "base" is the baseline engine.

## Where compression cost bytes and time (dev stores; raw/coder.txt)
- The engine had two coders seven times apart in speed: DEFLATE (programs 150-290 MB/s) and LZRC (30-45). Since DF129 priced reads, the serving profile rejects
  nearly every LZRC frame after paying to encode it, so everything hot was DEFLATE: 25 MB of programs and 41 MB of records of a 138 MB store (the rest is opaque).
- LZRC's 14-18% is mostly not adaptation. A window as long as the block, repeat distances and an optimal parse under plain Huffman codes give two
  thirds of it; coding values of one kind together gives the rest on delta programs. Their operations take 443 KB in order-0 columns against 567 in LZRC.
- 77% of program bytes are literals (machine code). Context-clustered literal codes gain at most 1% once LZ has run and slow decoding by 10-40%.

## What changed (zeros3.go, section 4b3)
1. **Static-column blocks.** LZ77 over the whole block; literals, tokens, distances and the two kinds of long length are columns with one Huffman code each, four streams
   where long. The marker-bit reader (zstd's fast loop, Giesen's variant 5) decodes 610 MB/s of symbols in pure Go.
2. **Static delta programs** (envelope version 5, `ZW4`, feature `xd5`): operations as columns, lowered straight into the executable form; literals and residuals as
   blocks. A frame takes it when smaller, in every tier. LZRC is tried only where it could pay.
3. **Static pack records** (pack codec 10, feature `packstatic`), for records over 4 KiB that DEFLATE shrinks, so opaque bytes cost nothing more.
4. **Cold packs are dense (LZRC) only where the store has a remote.** Dense packs stay dense when rewritten. Compressed packs move to a local cold tier unchanged.
5. New chunks and programs are priced at their expected static size: a twelfth off beyond 1.5 KB, where DEFLATE is well under the order-0 entropy (the gain
   comes from repeats). Without a price the planner kept more full versions. The rule was a flat ninth in freeze 2; three older planner tests failed on it at integration.

## Results
**Second held-out set** (8 families, fixed before its fetch, one freeze, nothing changed after it; two interleaved runs per arm; raw/second.txt)

| | base | new |
|---|---|---|
| delta programs, same plan, MB | 4.48 | **3.88 (-13.4%)** |
| compressed records, stored per logical byte | 0.303, 0.310 | **0.275, 0.269 (-11%)** |
| whole store, 44 MB of it opaque, MB | 63.5, 62.4 | 59.8, 61.1 (-4%) |
| maintenance CPU s / writes MB | 104, 102 / 96, 96 | 110, 121 (**+12%**) / 94, 86 |
| first reads in process, CPU s: whole / 4 KiB / 64 KiB / 1 MiB | 4.68, 4.37 / .71, .63 / 1.26, 1.16 / .85, .81 | 4.67, 4.50 / .71, .75 / 1.20, 1.19 / .84, .86 |

**Cold tier without a remote** (every pack recoded; raw/cold.txt), static against LZRC:

| | bytes, all / compressible | recoding CPU | whole reads p50 / CPU | 4 KiB p50 / CPU |
|---|---|---|---|---|
| second held-out set | +3.3% / about +7% | 100 to **26 s** | 22 to **9.6 ms** / 0.27x | 1.0 to **0.5 ms** / 0.38x |
| development set | +4.4% / +7.8% | 299 to **72 s** | 33 to 18 ms / 0.30x | 0.95 to 0.70 ms / 0.53x |

At 0.04 $ per CPU hour and 0.023 $ per GB month the recoding alone buys the extra bytes for over a year. This closes DF117's gap (cold reads 2.5-2.8x slower,
three quarters of placement CPU in the codec); an archive kept for years on a local disk stores up to 8% more of its compressible bytes than before.

- **The first held-out run failed** on reads: store -5.4%, but ranges took 5-15% more CPU (raw/first-and-dev.txt). The compiler had made four branches of the
  "branch-free" choice of a distance, and one loop held too many values for the registers. Freeze 2 changed the layout (a column per kind of length), expands each column
  in a loop of its own, chooses by masks and charges 2 bits per sequence in the parse. That set counts as development data.
- Development set, 8 epochs: compressible bytes -9%, read CPU -4 to -10%, maintenance CPU +8% (354 to 384 s), writes -9%.

## Tried and not kept
Order-1 and clustered literal codes; 8-byte hash candidates; two parses (one that reprices every 16 KiB is as good); deeper chains (0.2%); a resolve pass over packed operations
(spills); static blocks for records under 4 KiB (tables); raising existing DEFLATE records (they are copied when rewritten). Reference ceilings are in raw/coder.txt:
zstd-19 saves 10-13% on the same units, Brotli-11 13-18%, LZMA 14-18%.

## Integration of DF132, DF133 and DF134
Merged with their histories; every contributor line is present. Decisions here:
- Codec 8 and 9 stay with DF132, static records became codec 10. A reference record competes with the static coding of the same record; the smaller is stored.
- DF132 sampled every 4th record of a batch, which aliases when chunks and manifests alternate. It now samples by digest.
- DF133's sources and DF134's spans needed only merged feature lists, maps and producer sums. Their code is as delivered.

Combined engine on the second held-out set (now development data; two runs around one base run; raw/combined.txt): programs -13.4% and mean store -2 to -4% as before.
Records stored compressed or by reference take 15.4 and 14.7 MB for 60 and 55 MB of content, against 17.0 for 55. **Maintenance CPU 109 to 136-140 s (+27%)**: more than the 12% of
static coding and the 9% DF132 measured on collections. Reads vary by 20% between equal runs and show no clear change; peak RSS 902 to 706-727 MB.

## Final gates
One run each (raw/gate/). **Neither is a clean pass.** All corrections are in tests; the engine is the one the gates ran (blob 09f279f0). No gate was repeated.
- `validate.sh fast`: **exit 1** after 4 s on a stale test map. Map regenerated; the test lane, which had not started, then ran once: 2252 pass, 292 skip, **4 fail**. Three
  fixtures assert DEFLATE records. TestDF70PrefetchCachedPieces depends on arrival order and fails under load on the baseline too (18 of 160 runs); corrected, 400 of 400.
- `validate.sh authority`: **exit 1** (1802 s). Retire-all lane 2513 pass, **1 fail**; native lane 111 pass, **3 fail**; no unlisted skip. Three fixtures assume that no pack feature
  or `xd5` is written. TestFB13LocalizedRebaseRecovery: with DF132's references the expired base costs a third, so the rebase it expects no longer pays.
- Every failed test passes twice after its correction, in each mode it runs in.

## Limits
- One host. Static encoding runs at 7-9 MB/s, four to five times slower than DEFLATE: maintenance pays 8-12% more CPU. Small JSON programs stay in DEFLATE (tables).
- Stores that maintenance writes after the upgrade carry `xd5` and `packstatic`, and older builds refuse them, as with every format before.
- Offloading a static pack later, once a remote is added, fetches whole records (as DEFLATE does); it is not recoded unless it is rewritten.
- `authority revert -all` keeps `packstatic` and `packref1`, like all pack features: older builds stay locked out after a revert.
- The planner still searches with DEFLATE trials. No GOAMD64 build was changed.

## Interfaces for DF136
`xdProg` is unchanged: a new source needs nothing here. `scEncoder.block/program`, `scDecode`, `scLower`; `packCompressor.static`; `xdCoders` and `noStaticFrames` (ablation).
Taken: envelope version 5, frame mode 64, `ZW4`, pack codecs 8-10, features `packref1`, `source1`, `packstatic`, `xd5`, representation kind 20.

## Tests and commands
zeros3_df135_test.go: round trips, damage and two fuzz targets, malformed frames, ZW4, lifecycle with refusal by a peer without `xd5`, records with scrub repair and tier moves,
the cold coder, references beside static records. Combined engine: 684 pass (normal) and 675 pass (retire-all), 0 fail; 43 race-built tests clean (raw/suites.txt).
`code/life.sh CORPUS OUT ARM...` (DF125 s3panel; corpora by DF127's fetch127.py with code/corpora.tsv), `code/cold.sh`, `code/rdab.sh`, `code/ref.py`; the lab file's header says how to
build it. Read: RFC 8878 and zstd 1.5.6 huf_decompress.c, Giesen on Huffman decoders, xz and OpenZL (columns by kind).
