# DF76 · LZRC range coding and parse efficiency

**Verdict: DF76_READY.** Baseline research/next `6a060cad0` (DF73_DF74_INTEGRATED). The format does not change:
old streams decode identically, and baseline builds read candidate-written cold packs (and the reverse) exactly,
with `verify -deep` passing both ways (`raw/cross-build.txt`). Three changes in `zeros3.go` §4b2:

1. **Decoder (D76-D).** Profiling showed `rcDec.bit/tree/reverse/direct` cost 117–331 against Go's inline budget
   of 80, so every bit outside literals went through a call and memory. The literal loop also paid for spills
   and an L1 load on each bit's dependent chain. The coder now lives in locals. Control bits (isMatch, isRep,
   choice) branch, because they are predictable (book Ch. 10: a select turns control into data dependence).
   Tree bits use a branch-free select, and both children's probabilities are loaded before the bit resolves.
   That takes the load off the bit-to-bit chain (Ch. 9), as in xz's x86-64 asm, which was read at `59fe2836`.
   Literals decode in small register-ABI functions, and short matches with dist ≥ 8 copy as two words.
   Normalization runs before each bit, plus once after the last symbol, so input consumption is unchanged.
   **Result: decode 1.36–1.78× (geomean 1.46×) on 24 panel cells** (`raw/dec-ab-final.txt`). On the same files
   it now beats system xz 5.4.5. Engine 4 KiB cold range p50 is −18% to −35%.
2. **Repeat screen (D76-S).** The order-0 screen (≥7.9 bits/byte → skip) rejected every block of repeated
   high-entropy fragments, and 9 of 15 blocks of a real /usr/share/doc `.gz` mix. Those records fell back to
   DEFLATE. When order 0 says "random", a greedy 8-byte-hash scan now asks whether repeats cover ≥1/16 of the block
   (≈250 MB/s, run only on random-looking blocks). Engine cold bytes: repeat −65.5%, gz −0.65%. Random and
   once-compressed data are still rejected. The scan does not look into the dictionary prefix.
3. **Two-step parse (D76-P).** On identical 64 KiB blocks, xz's LZMA1 encoder was 1.1% (preset 6) to 1.4% (9e)
   smaller than LZRC (`raw/screens.txt`). Following xz's `lzma_encoder_optimum_normal.c`, the parse now also
   offers *literal+rep0* and *rep/match + literal + rep0* paths, with xz's guards: literal+rep0 only when the
   literal did not already reach the next node, normal matches skip lengths a rep0 covers (`start_len`), and
   tail length is capped at nice. Nodes carry a `tail` length, and emit codes the parts as ordinary operations.
   **−0.54% stored bytes on ordinary families (none worse, −1.2% on binaries) for +11.5% encode CPU**
   (median of 7 interleaved runs; A/A 1.4%; `raw/enc-ab-ordinary.txt`). Engine cold pass CPU is +1% to +15%.

## Frontier and rejected alternatives (dev+confirm panels, `raw/`)
| option | bytes | encode CPU | decision |
|---|---:|---:|---|
| two-step parse, depth 16 / nice 48 (adopted) | −0.57% | ≈1.11× | default |
| same, without xz's guards (p1) | −0.59% | ≈1.16× | dominated |
| same, longest match only | −0.51% | not cheaper | rejected |
| two-step, depth 24 / nice 48 | −0.86% | ≈1.25× | not default; a deep setting would be a new mode |
| DF75 parse, depth 32 / nice 96 | −0.59% | ≈1.36× | dominated by two-step |
| nice 32 with two-step | −0.32% (JSON/ndjson +0.9…1.5%) | ≈1.0× | rejected: text regresses |
| adaptive-rate / dual-rate probabilities (needs a codec generation) | −0.4…−2.0% (≈−0.8%) | decoder +ops/bit | rejected: below a new-generation bar |
| per-record lc 0/1/4 or pb 0 (format flag) | ±1%, mixed | — | rejected |
| 128 KiB blocks (already readable via `-record-blocks`) | −1.3% dict / −3.4% nodict | ≈1.05× | not default: 4 KiB range decode ×2 |

Direct (unmodelled) distance bits are 10–17% of LZRC output. They are close to uniform at these window sizes, and
no model screen moved them. Encoder `find` is a pointer-chasing chain walk over an L2-resident window. Its line
profile is load latency (chain and window loads), and no output-identical rewrite paid. Neither did
inlining `rcEnc.bit`: it costs 118 even with an out-of-line renormalize. The read path already decodes a
record's blocks in parallel (DF29) and pools dictionary-prefixed windows. Model copy and window setup are under 1% of
a block decode, so lazy model initialization was not pursued.

## Engine lane (`raw/cold-lane-final.txt`, first compressing cold pass, medians of 2 interleaved reps)
Cold bytes src −0.04%, logs −0.46%, json −0.57%, bin −0.68%, conf bin −1.77%, conf json −0.44%. Range p50
in µs: src 1098→722, bin 1945→1464, logs 901→585, conf src 1030→687. Whole-read CPU 0.5–0.97×, except dev logs
(1.25× of a 3 ms total) and the newly compressed repeat/gz. Costs: the repeat and gz families now spend real LZRC work (pass CPU 10.7× and 3.6× of a tiny
DEFLATE pass). gz p99 4 KiB ranges rise to ≈2 ms on its newly LZRC-coded records, which is the ordinary price of a
cold LZRC block.

## Correctness (`raw/tests.txt`)
Test-only DF75 decoder `lzrcDecodeRef` serves as the oracle in `TestDF76DecodeDifferential` and in
`FuzzDF76DecodeDifferential` (1.7M execs). The checks cover output, model, refusal, truncation, overrun, extra
input, mutations, dictionary prefix and warm model. `TestDF76XZVector` is an independent xz stream: both
decoders rebuild its input exactly, then refuse its end marker. `FuzzDF76RoundTrip` exercises the
limit/refusal contract. Also run: `TestDF76RepeatScreen`, `TestDF76TwoStepParse` (stats cover every byte), and
76 focused LZRC/cold/delta tests. The encoder golden (DF51) and producer identity (kinds O, P) were regenerated
deliberately. Reproduce: `code/mkcorpus.sh`, then build `code/zeros3_df76lab_test.go.txt` with `-tags df76lab`
and run `code/decab.sh` / `code/encab.sh` and `TestDF76Cold`.
