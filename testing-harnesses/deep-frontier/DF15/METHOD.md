# DF15 methods and analysis

## Cost model and what is exact

The native record codec is DEFLATE level 6 with a 32 KiB history, applied
independently per record. A record therefore pays (a) the matches its
first 32 KiB could have taken from the preceding bytes, (b) one stream
of framing and Huffman tables, and (c) 96 B of record header and index
entry, plus 36 B per root member that names it. Because records are
independent streams, the payload of any segmentation of one object is
exactly additive over its records. The same holds for XD frames, which
are independent DEFLATE streams. Both facts make shortest-path dynamic
programming exact over any finite set of candidate boundaries, with
actual compression of each candidate interval. No Monge or monotonicity
property is assumed or needed; the price is one compression per
candidate interval.

Sharing breaks additivity across objects: a content is paid once
whatever number of paths use it. The joint problem is a set of
source-to-sink paths (one per object) over interval edges, coupled by
facility activation of contents. The MILP (`oracle.py`) has one binary
per edge and per content, flow conservation per object and `x_e ≤ y_c`.
Alternative partitions are mutually exclusive path choices, so DF12's
maximum-closure construction (independent binary activation with
implications) does not apply. The MILP is exact for this additive
surrogate within the finite catalog; it agreed with exhaustive
enumeration on 300 random catalogs. Its LP relaxation was integral on
all but one solved authentic and synthetic instance; this is observed,
not guaranteed. Native allocation (packs, compaction, 4 KiB blocks,
manifests) is measured by placing the solution, not by the objective.

## Literature and what the implementation inherits

- Content-defined chunking (LBFS; gear CDC as in FastCDC): local
  boundary decisions give edit locality but no compression awareness.
  DF15's snapped boundaries depend on up to 32 KiB of preceding content
  through the crossing-match score, so their resynchronization radius is
  the CDC radius plus that window. No CDC guarantee carries over.
- Optimal text partitioning for compression (Ferragina, Nitto and
  Venturini) gives (1+ε)-approximate partitions with few compressor
  calls under a monotonicity assumption on the compressor. DEFLATE is
  not strictly monotone, so DF15 instead solves exactly over a thinned
  candidate set (32 KiB steps for frames, ±T/4 CDC candidates for
  records). The guarantee is exactness within those candidates only.
- Relative LZ, VCDIFF and dictionary or patch-from compression code a
  target against a reference. Native XD is a COPY/ADD relative coder
  whose literals do not see copied bytes; DF15 measured base-aligned
  32 KiB dictionaries as the strongest DEFLATE-compatible form of that
  context (see the DF16 handoff in the report).
- Grammar compression (smallest grammar is NP-hard) and bidirectional
  parsing explain why exact shared segmentation is solved only on
  bounded catalogs here; no polynomial claim is made for the joint
  problem. The oracle is used to bound architectures, not as an engine.
- Deduplication-aware delta (similarity-detected bases, multi-base
  delta) motivates the comparison with native delta, which already
  takes up to four verified bases.

## Break-even length of a shared record

Let a content R of length L occur k times inside compressed streams at
in-context cost L/ρ each. Making it a record saves at most
k·L/ρ − C_ind(R) − h − k·r, and C_ind(R) ≥ L/ρ. It can pay only when
L > ρ(h + k·r)/(k − 1). For h = 96, r = 36, k = 3: L > 102ρ. MDN's
in-stream ratio ρ ≈ 18.7 gives 1.9 KiB; M4 tar (ρ ≈ 4.8) gives 490 B,
before the extra window loss of the neighbours. Native XD copies average
115–140 B on these histories, so most reuse lies below break-even for
any record architecture. This bound ignores neighbour losses and so is
optimistic for segmentation.

## Fixed-count boundary placement bound

For a fixed record count the full-history stream cost of the same
fragments (`ctx_streams`) bounds what boundary placement can recover.
Exact snapping within ±T/4 recovers 0.2–1.35% against gaps of 0.9–15%.

## Frame segmentation

A point read inflates its whole frame program. Span frames bound the
target bytes per frame; program-budget frames bound the inflated bytes
directly (budget plus at most one op header), whatever the edit density.
Both are single pass and need no new format: frame spans are explicit in
the header and the reader locates frames by offset. The exact frame DP
minimizes stored bytes plus λ times expected inflated bytes per uniform
point read; it is exact within 32 KiB candidate cuts and a 1 MiB span cap.

## Complexity

| Mechanism | Construction | Memory | Notes |
| --- | --- | --- | --- |
| Generalized CDC | O(n) | O(1) | T = 64 KiB equals native CDC v1 (test). |
| Crossing-match model | O(n) | 4n B + 256 KiB | Greedy 32 KiB-window LZ, difference array. |
| Snapping, model | O(n + candidates) | O(candidates) | No compression calls. |
| Snapping, exact DP | Σ\|K_i\|·\|K_{i−1}\| compressions | O(candidates) | About 0.3–1.1 s per object here. |
| Catalog | edges × compression | edges | About 4 min for a 256 KiB × 3 MDN window (709,281 edges). |
| MILP | exponential worst case | edges + contents | 0.3–339 s per instance here. |
| Program-budget frames | O(n) | one frame program | Same as span frames. |
| Frame DP | (n/step)·(cap/step) compressions | O(n/step) | 7–27 s per 15 MB target. |
