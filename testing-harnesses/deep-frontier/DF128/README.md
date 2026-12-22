# DF128: cheaper candidate generation for the storage optimizer
Baseline research/next 16e2c009 (engine ca0edac9). Contributor slot 1; DF131 integrates and qualifies. Engine blob f36aade0.
No persistent store format, flag or default policy change. One new kind of disposable plan-cache entry (`H`).
Host: 4 vCPU 2.1 GHz, 15 GiB, ext4. MB = 10^6 bytes. base = baseline, new = this engine; runs interleaved.

## Cost map at the baseline (dev online lifecycle, 60 CPU-s of slices; code/lab.py, ev.py)
Index builds 18% (two thirds re-index a base seen before), matching 12%, trial encodes 7%, solver 10%, final LZRC encodes 9%,
decoding for planning about 4%. DF125's figures (15% index, 14-17% decoding) do not describe the current engine.

## Changes (zeros3.go)
1. **Stepped COPY index** (`dwDcoreLocalParams`, `matchStep`). A match the default slack (32) takes has 33 bytes or more, so indexing every
   16th base position and probing every target position finds it. The dense index did the reverse, and above 1 MiB also
   sampled anchors. A bitmap answers empty probes; 8-bit checks of the bytes beside the window, kept in the entry, reject
   short repeats without reading the base. Slacks below 31 and the non-region generator keep the dense index.
2. **Same matcher for contents over 32 MiB** when the base is held in memory (up to `rgMemSource`, 256 MiB). Larger bases stay dense.
3. **Outside components are not priced** in an online slice (`extOnly`): each slice read and compressed raw chunks of the rest of the store.
4. **Raw chunk prices survive a restart** (`keepPrices`, kind `H`, keyed by the piece list, own producer sum).
5. Chunks are priced once, not twice; a missing price no longer discards fingerprints; format verdicts are remembered per
   process (`sniffRep`, `sniffNoModel`); the framer cuts frames from sized buffers.

## Results
**Second held-out set** (7 families, 727 MB; fixed before its fetch, nothing changed after it; raw/*-second*):

| | base | new |
|---|---|---|
| online lifecycle: maintenance CPU, s | 496 / 496 | **433 / 402** |
| authoritative MB at epoch 7 / end | 142 / 137 | **124 / 113** |
| plan cache at the end, MB | 20.3 | 21.2 |
| peak RSS, MB | 2191 / 2169 | 2295 / 2308 (**+6%**) |
| maintenance writes, MB | 325 / 283 | 329 / 330 |
| read every release once, cold, s | 8.9 / 8.3 | 6.8 / 6.5 |
| slowest release, cold, ms | 4111 / 3831 | 4947 / 4678 (**+21%**) |
| one-shot plan, histories: CPU s / planned MB / RSS MB | 176 / 112.2 / 1422 | 160 / 108.7 / 1575 |
| one-shot plan, wheels: CPU s / planned MB | 5.8 / 20.08 | 4.0 / 20.08 |
| restart with 1 GB of idle media: CPU s / MB read | 7.9, 7.8 / 2460 | 3.9, 3.4 / 340 |

Matcher alone: index 1325 -> 453 ms, match 2066 -> 1588 ms, programs 3.7% smaller (JSON 38-55%, TypeScript 24-39%).
Every object was read back exactly and `verify -deep` was clean in every run.

**Dev set** (measured on an earlier build, n4, before the side checks): maintenance CPU 59.7 / 61.3 -> 41.9 / 45.4 s, RSS 461 -> 375 MB,
authoritative 67.9 -> 67.3 MB; versioned directories 54.9 -> 43.9 s (one run each).

**The first held-out run failed.** With 16 slots and no side checks, one-shot planning of bundled JavaScript took 13% more CPU (79.9 ->
90.6 s): several repeats were verified at nearly every position. After the fix the same store takes 75.4-79.2 s against
80.9-84.3, planned bytes -1.0%, and its online lifecycle 246 against 265 CPU-s (one run each). That set counts as development data.

## Missed candidates (bounded comparison, code/matchbench)
A reference that indexes every position with 16 slots gives programs 0.7% smaller than the new index over the second set, but JSON
catalogues up to 52% smaller (36.6 KB dense, 16.4 new, 7.8 reference, for a 20 MB file). There the right repeat is not among the first eight.

## Tried and not kept
- **Persistent or cross-slice index.** After change 1, repeated builds are 1.6 of 51 s (dev) and 7.9 of 250 (first held-out set); a
  table is 8-32 MB per base. It does not earn its bytes. Repeated decodes are about 6% there and would need hundreds of MB of RAM.
- **Dropping trials by estimate.** Envelope / estimate ranges from 0.32 to 1.30; "within 1.1x of the target's best" would drop 9 of 14
  selected options, because depth and version order decide, not size alone (raw/trials-dev.jsonl.gz, code/trials.py).
- 16 slots (JSON programs 9% smaller instead of 4%, but matching plotly.js twice as slow); step 8 (twice the index for under 1.5%
  except JSON); a larger diagonal cache (no effect).

## Limits
- The slowest release is a 98 MB ELF that is now stored smaller and reads slower. Peak RSS rises where bases are large.
  The likely cause is that smaller tables admit more bases at once under the same 64 MiB budget; this was not proven.
- Two runs per arm, one host. Differences under about 5% are not claims. The gain shrinks where final encodes and proofs dominate (7% on set 1).
- Prices are kept for contents of 64 KiB and more. The first pass after an upgrade starts cold for the changed kinds.

## Tests (raw/suites.txt). No fast, authority or other blanket gate was run
- zeros3_df128_test.go (7 tests). Focused groups of code/suite.sh on the final engine: normal 346 pass, retire-all 337 pass, 0 fail. Race clean.
- The crash matrices of B8/B10 ran once, on the first checkpoint (pass), not on the final engine; publication code is unchanged.
- TestDF84WindowedReuseExact compared a streamed with an in-memory pass. They now use different indexes, so it checks each index
  against its own unpooled reference; assertions are unchanged. TestDF45ProducerMutations lists the new kind `H`.

## Handoff to DF131
- Regenerate on the combined tree: section index of zeros3.go (not updated here) and producer sums (ZEROS3_PRODUCER_UPDATE=1).
- Conflicts to expect: `cdcOpt`, `keepOpt`, `extRefs`, `generate`, `cachedFeatures` (now returns `priced`), `wparams`, `xdEncodeFramed`.
- DF129: `g.cphys` lacks components only the outside names in lean slices; they are a constant of the objective. The solver's `wholeCost` is
  now 10-14% of slice CPU. Better matches make more large deltas win, so whole-read weight matters more.
- DF130: envelopes differ from the baseline's for the same pair; the format is the same. Final LZRC encoding and proofs are the largest rest.

Commands: `S=<scratch>`; code/mkstore.sh, plan.py, life.sh + sumlife.py, quiet.py (headers); corpora: DF127's fetch127.py with code/corpora.tsv.
