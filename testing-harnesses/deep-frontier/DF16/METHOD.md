# DF16 methods and analysis

## What is measured, and how exactly

All research sizes are exact DEFLATE level-6 stream lengths (`compress/flate`,
the native frame codec), plus the native per-frame header bytes (span,
mode, payload length) and, for primed frames, the descriptor bytes. Frames
are independent streams, so a frame's payload depends only on its program,
its coding and its dictionary; per-frame choices are exactly additive
within one envelope. "Pre-placement" figures exclude record files, packs,
4 KiB rounding and the first version; native figures are `stat` block
allocation of the whole store (`DF8_CONTROL_ALLOC`) in the DF8 lifecycle
states, measured by placing what the optimizer actually published.

Development frames are produced by `df16Framing`, which mirrors
`xdEncodeOpsSum` (and DF15's program budget) byte for byte; ops come from
the native matcher (`dwDcoreBuildIndex`/`Match`, refinement as in
`bestDelta` for multi-base runs).

## Long-window decomposition (`longwindow.py`)

For each later version: DEFLATE and LZMA2 (64 MiB dictionary, preset 6)
of the version alone; LZMA conditional cost `xz(prefix‖v) − xz(prefix)`
with all earlier versions (DF15's estimate) and with only the nearest
base; zstd level 19 with long-distance matching as an *actual*,
separately decodable incremental encoding (raw-content dictionary =
prefix, `--patch-from`; every output decoded and compared); and the
native 128 KiB XD program compressed per frame (DEFLATE, LZMA, zstd), as
one stream, as one LZMA stream conditioned on the base, and its literal
bytes alone. The chain of ratios from native XD to the LZMA conditional
cost then attributes the gap:

| Step | MDN k=1 | M4 tar k=1 | BusyBox k=1 |
| --- | ---: | ---: | ---: |
| Native XD frames (DEFLATE) | 458,790 | 1,425,130 | 914,779 |
| … one DEFLATE stream (frame independence) | 390,120 (−15%) | 1,329,807 (−7%) | 906,786 (−1%) |
| … one LZMA stream (codec) | 288,421 (−26%) | 833,683 (−37%) | 795,701 (−12%) |
| … LZMA with the base as context (literal context) | 277,126 (−4%) | 791,491 (−5%) | 713,712 (−10%) |
| LZMA conditional on the base (representation) | 213,571 (−23%) | 666,921 (−16%) | 656,904 (−8%) |

Audit of DF15's handoff: the cumulative-prefix difference is the exact
marginal size of one solid stream, so its sum is real for solid
compression; it is not separately decodable. Conditioning on all earlier
versions instead of the nearest saves ≤0.7% (MDN k=2: 175,749 vs
176,920). zstd patch-from, which is decodable from the base alone, costs
1.07–1.28× the LZMA conditional figure (grep tar 1.33–1.39×, emoji JSON
0.94–0.97×). Both need the
whole base to decode any byte. Codec-only gains at the native frame
granularity are LZMA −8.6% (MDN), −13.3% (M4 tar), −8.8% (BusyBox),
−10.8% (SQLite .so); zstd gives −1.2% (grep tar) to −8.6% (emoji JSON).

## Dictionary selection

**Formulation.** For a frame with program P, choose a dictionary D of at
most 32 KiB, a concatenation of byte ranges of the envelope's bases,
minimizing |desc(D)| + |DEFLATE(P | D)|. DEFLATE reaches a dictionary
byte only within 32 KiB of the current position, so the objective is not
additive over ranges and not submodular in general (two ranges compete
for window distance; matches are parsed greedily).

**Proxy.** A literal 6-gram of P is *needed* when P does not already hold
it within the window; grams located in more than 64 base positions are
*common* (nearly every range holds them) and are ignored. Covering
needed grams by base blocks is maximum coverage — monotone submodular —
and lazy greedy is a (1−1/e) approximation *of the proxy only*.
Candidates: greedy cover by 4 KiB blocks, by 8 KiB blocks, and the best
aligned 32 KiB window by summed block counts. Each candidate is then
evaluated exactly; the smallest payload (or the unprimed frame) wins.

**References.** On sampled frames (`TestDF16Oracle`): exhaustive single
32 KiB windows over the whole base at a 4 KiB stride, and exact greedy
assembly (each step adds the block, from the 48–64 best by proxy, whose
exact compressed reduction is largest). Neither is a global optimum. The
heuristic reaches −7.7/−9.7% (MDN) against −8.2/−10.3% for exact greedy,
−4.6/−6.9% against −5.4/−7.8% (M4 tar) and −15.7/−16.8% against
−16.5/−18.0% (grep tar), with 4–9 exact evaluations per frame instead of
3,600–5,000. On binaries the proxy is weak (BusyBox −0.4 to −1.3%
against −2.2/−2.4%); the exhaustive window is the better reference there.

**Ablations** (`raw/select-*.log.gz`): DF15's weighted-centre window
reproduces exactly (−2.9/−3.5% on MDN at 128 KiB spans); the centre
window holds ~1.7k of ~130k needed MDN grams per version, against ~60k
elsewhere in the base. Block size 4 KiB beats 0.5–1 KiB (descriptor and
contiguity) and 16 KiB (coverage). Gram length 4–8 changes results by
≤0.9 points. Sources from older, non-COPY versions add ≤0.1% (emoji DB:
up to 2.7%, three frames) and would add a dependency, so the native
encoder draws only from bases the envelope already declares.

## Program coding

Frame programs interleave literals with COPY headers whose offsets are
absolute. Coding variants (`df16Recode`, native `xdRecode`): copies
whose offset is within ±127 of the previous copy's shift use a
zigzag shift change (tag 2), others stay absolute; optionally all
literals precede the op stream (split). Pure relative offsets lose 17–23%
on JSON (re-referenced base strings repeat their absolute offsets) and
win 16–31% on SQLite pages; the hybrid never loses materially, so the
encoder picks per frame among native, hybrid inline and hybrid split.
Field-separated streams were no better than split (`raw/program3.log.gz`).
This is a codec-side change, attributed separately from dictionaries.

## Shared, stored and restartable context (`TestDF16Shared`)

Same frames, 128 KiB spans. Group-shared borrowed dictionaries (one per
4, 16 or all frames, descriptor once) lose to per-frame dictionaries by
0.7–4.3 points on MDN and M4 tar; descriptors cost 10–20 B per frame, so
sharing pays only through dictionary reuse in reads. A stored dictionary
built from the target's own literals (1 KiB pieces by cross-frame gram
coverage), charged its compressed bytes plus 96 B, reaches −6.4/−8.4%
(MDN) but stays above per-frame borrowed context everywhere and is
neutral or negative on binaries and databases (−0.0 to +4.0%). Restartable chains that prime
a frame with the previous frame's program reach −9.1/−9.6% (R = 4) and
−10.5/−11.3% (R = 8) on MDN, but a point read must inflate (R+1)/2
frames on average, the same trade as a larger frame.

## CDC records with their original context (`TestDF16CDCContext`)

Native CDC records primed with their predecessor chunk recover the whole
gap to one continuous stream: 3.9% (MDN), 2.9% (M4 tar), 4.2% (grep tar),
0.8–1.3% (JSON, SQLite, BusyBox), 0% on compressed content. That is the
ceiling for any record-level context scheme at native chunk sizes, at the
price of a second chunk read per chunk read and of pinning predecessors
across deduplication contexts.

## Complexity of the native encoder

| Step | Time | Memory |
| --- | --- | --- |
| Literal gram set | O(literal bytes) | one map entry per distinct literal gram |
| Base scan | O(base bytes), one filter probe per position | 2 MiB filter; ≤64 positions per gram |
| Per-frame need set | O(frame literal bytes) | per-frame map |
| Greedy cover | O(E log B), E gram-block incidences | E |
| Exact evaluation | ≤ 1 + 2×2 + 3×2 DEFLATE runs per frame | one primed writer per run |

A primed frame read rebuilds ≤32 KiB from its bases through the body's
verified `ReadAt`, then inflates as before.
