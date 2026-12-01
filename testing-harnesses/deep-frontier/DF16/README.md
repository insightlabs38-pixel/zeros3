# DF16 · Shared compression context across immutable records

## Decision

Base-derived dictionaries are a real but modest native lever. Selecting
base context by the literals a frame actually lacks, instead of DF15's
centre window, roughly triples the dictionary gain, and a per-frame
choice of copy coding adds a second, independent saving. Natively, with
unchanged framing, the pair lowered visible allocation 1.3–16.0% on seven
development families. On held-out data the frozen rule for the primary
configuration (`delta_dict` + `delta_coding`) **failed**: −5.2% and −5.1%
on two families, −1.9% on a third against a 2% threshold, while two of
five compressible families never became deltas in any lane. The
secondary configuration that also tries a 512 KiB / 32 KiB-program
framing **passed** all four frozen rules (−7.8%, −2.1%, −5.4%; warm reads
≤1.26×; 147/147 cells reproduced). Both stay opt-in research
functionality; defaults are unchanged. Costs are real: cold 4 KiB reads
1.4–2.3× slower, 20–90× more encoder CPU (1–5 s per object), and after replanning every
lane converges to the same survivor, so the gain lasts while history is
retained. The long-window gap is mostly codec strength and frame
independence, not base context.

## Where the context is lost

DF15's long-window opportunity, decomposed on the same programs
(`longwindow.py`, MDN v5.5→5.6, bytes):

| Step | MDN | M4 tar | BusyBox |
| --- | ---: | ---: | ---: |
| Native XD frames (128 KiB spans) | 458,790 | 1,425,130 | 914,779 |
| … as one DEFLATE stream (frame independence) | −15% | −7% | −1% |
| … as one LZMA stream (codec strength) | −26% | −37% | −12% |
| … LZMA with the base as context (literal context) | −4% | −5% | −10% |
| LZMA conditioned on the base (match representation) | −23% | −16% | −8% |

Literal context is a small slice once a stream sees all its own
literals; per-frame DEFLATE loses most where frames cut that context and
where COPY headers (~60% of the compressed MDN program) are coded as
absolute offsets. The cumulative-prefix LZMA figure is the exact marginal
cost of one solid stream, not a decodable record; zstd patch-from, which
is decodable from the base alone, costs 1.07–1.28× it (grep tar 1.39×,
emoji JSON 0.94×) and still needs the whole base for any byte. Older
versions beyond the nearest add ≤0.7%. [Method](METHOD.md) ·
[Audit](AUDIT.md)

## Base-derived dictionaries

DF15's single centre window reproduces byte for byte, and so does its
combined result (MDN −11.4/−15.0% before placement), but program-budget
framing alone gives −10.2/−14.0% of it; the dictionary adds ~1.1 points. The
centre window holds ~1.7k of the ~130k literal grams per MDN version that
the program cannot supply itself; ~60k sit elsewhere in the base. Choosing
base blocks by literal-gram coverage (lazy greedy max coverage, 4/8 KiB
blocks, plus the best 32 KiB window, then exact evaluation) at native
128 KiB spans, payload before placement:

| Family | Centre window (DF15) | Literal-driven | Exact-greedy reference¹ |
| --- | ---: | ---: | ---: |
| MDN k=1 / k=2 | −2.9 / −3.5% | −7.5 / −9.3% | −8.2 / −10.3% |
| M4 tar | −2.1 / −2.8% | −5.4 / −7.0% | −5.4 / −7.8% |
| grep tar | −6.3 / −5.6% | −15.1 / −15.6% | −16.5 / −18.0% |
| BusyBox | −0.8 / −0.7% | −1.3 / −1.1% | −2.2 / −2.4% |
| emoji, RFC, compressed, checkpoints | ≤ −3.9% | ≤ −3.9% | — |

¹ Sampled frames; ~4,000 exact evaluations per frame against 4–9. Not a
global optimum (the objective is neither additive nor submodular).

Sources beyond the COPY bases add ≤0.1%, so dictionaries stay inside the
existing dependency closure. Sharing one dictionary across 4, 16 or all
frames loses 0.7–4.3 points to per-frame dictionaries; a stored
dictionary built from the target's literals is worse than borrowed
context everywhere and net negative on binaries and databases. Priming a
frame with its predecessor's program (restartable chains) matches larger
frames at the same inflation cost. At native CDC sizes the whole gap
between independent records and one stream is 0–4.2%, which predecessor
priming recovers but at a second chunk read per chunk.

Copy headers were the larger lever on structured binaries: coding a copy
offset as a small shift change when it stays within ±127 bytes (and
optionally moving literals ahead of the op stream) saves 1–3% on
binaries, 16–31% on SQLite pages and 0–2% on JSON, where absolute
offsets of re-referenced strings repeat (pure relative offsets lose
17–23% there). Encoders choose per frame.

## Native implementation

Opt-in, default off: `delta_dict`, `delta_dict_window`, `delta_coding`,
`frame_program` (DF15's rule, byte-identical to `framing.patch` on 12
configurations) and `frame_alt_span`/`frame_alt_program`. Envelopes that
use them are XD version 2: the frame mode becomes flags (deflate,
dictionary, split literals, shift copies), primed payloads carry a
descriptor of ≤16 ranges of the envelope's own bases (≤32 KiB), and the
reader rebuilds the dictionary through the base bodies' verified
`ReadAt`. No dependency, GC root or retention changes. Version-1 readers
reject version 2, stores carry the `xd2` feature, transfer refuses peers
without it, and with every knob off envelopes are byte-identical to
version 1. The planner charges each frame's dictionary ranges as base
reads.

Development, native visible allocation against `delta` (`raw/dev-summary.tsv`):

| Family | CDC | delta | coding | dict | dict, one window + coding | dict + coding | + alt framing |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| MDN JSON | 2,490,368 | 1,511,424 | −6.2% | −10.3% | −13.6% | −16.0% | −16.0% |
| M4 tar | 8,966,144 | 4,902,912 | −3.3% | −3.0% | −5.3% | −6.3% | −6.3% |
| grep tar | 8,572,928 | 3,239,936 | −1.1% | −0.8% | | −1.9% | −2.4% |
| BusyBox | 3,330,048 | 3,121,152 | −1.8% | −0.4% | −2.1% | −1.3% | −9.4%² |
| SQLite .so | 2,363,392 | 2,363,392 | 0% | 0% | | −5.9% | −7.6% |
| emoji JSON | 327,680 | 196,608 | −10.4% | 0% | −10.4% | −10.4% | −10.4% |
| emoji DB | 446,464 | 299,008 | −11.0% | +1.4% | | −12.3% | −12.3% |

² Pruned survivor +68% and whole reads 6× slower: the larger frames
changed the planner's survivor choice.

Warm signed 4 KiB p50 stays within −27%…+28% of `delta` for
`dict+coding` and improves with one window (MDN 0.48 → 0.28 ms). A
fresh-context 4 KiB read pays for the dictionary's base chunks: MDN 0.63
→ 1.27 ms with multi-range dictionaries, 0.67 ms with one window. DF15's
open question is answered negatively: a 512 KiB or 1 MiB span cap does
not recover the program-budget read penalty (emoji JSON warm 4 KiB p50
2.2–2.5 ms against 0.64 ms), because the cost is inflating 64 KiB
programs, not the span. Optimizer CPU rises 1.7–5.7× (MDN 41 → 130 s,
M4 48 → 202 s, BusyBox 7.6 → 43 s; alt framing up to 338 s).

## Frozen confirmation

Seven families never used before DF16 ([protocol](FROZEN.md), frozen and
committed before any held-out read), fetched twice; the second fetch
reversed family and lane order and matched all 21 objects. Visible
allocation, acquisition A, against `delta`:

| Family | CDC | delta | coding | dict | one window + coding | dict + coding | + alt |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| caniuse JSON | 1,384,448 | 626,688 | −2.0% | −1.3% | −5.2% | −5.2% | −7.8% |
| TypeScript JS | 4,759,552 | 1,937,408 | −1.5% | −0.4% | −1.9% | −1.9% | −2.1% |
| sed tar | 7,041,024 | 3,182,592 | −2.7% | −2.6% | −4.6% | −5.1% | −5.4% |
| libcurl .so, caniuse SQLite | | = CDC | = | = | = | = | = |
| sed .tar.xz, Pythia (controls) | | = CDC | = | = | = | = | = |

| Rule (frozen) | dict + coding | one window + coding | + alt |
| --- | --- | --- | --- |
| Storage: never worse; ≥2% on ≥3 of 5 | FAIL (2 of 5) | FAIL (2 of 5) | PASS (3 of 5) |
| Access: warm 4/64 KiB p50 ≤1.5× | PASS (0.86–1.16×) | PASS (0.80–1.23×) | PASS (0.90–1.26×) |
| Lifecycle: pruned, replanned | PASS | FAIL (TypeScript replanned +16 KiB) | PASS³ |
| Reproduction: A/B within one block | PASS (147/147) | PASS | PASS |

³ Added after acquisition A and disclosed: the frozen replanning list
omitted `alt`; it was run on the same held-out data under the same rule.

Cold isolated 4 KiB reads (not a frozen rule) rose from 2.0–2.4 ms to
3.9–4.7 ms with multi-range dictionaries and 2.9–3.4 ms with one window,
because the dictionary's base chunks are fetched before the frame
inflates. After deleting the older versions the pruned survivor stays
1.9–4.4% smaller with dictionaries; replanning then re-encodes every
lane to the same survivor bytes. Optimizer CPU rose 2–4× (sed tar 27 →
106 s, `alt` 148 s); caniuse SQLite lanes took 354–669 s and 1.3 GB of heap
to plan deltas the optimizer then rejected. Replanning exposed one engine defect, fixed
before the replanning receipts: a primed envelope whose base survived
only as a retained body crashed the planner's layout (it now rebuilds
the dictionary through the authority reader; regression test added).
[Verdict](raw/confirmation-verdict.txt) · [Summary A](raw/confirmation-a-summary.tsv) ·
[Summary B](raw/confirmation-b-summary.tsv)

## Qualification

The six DF16 engine tests pass under the race detector (default
envelopes byte-identical; round trips through the engine and an
independent reference decoder; corruption of headers, modes,
descriptors, dictionaries, programs and 300 random envelopes; native
publish, concurrent signed range reads, reclaim, reopen, retirement,
replanning over retained bases; export/import, refusal of peers without
`xd2`, tier relocation and repair). A 120 s fuzz run executed 467,414
frames. The authority, delta, planner, DF15 and DF16 suites pass in
398 s. `zeros3.go` builds standalone and imports only the standard
library. [Reproduction](REPRODUCE.md) · [Evidence](raw/)

## Handoff to DF17

- Literal context is nearly exhausted inside DEFLATE frames; what remains
  is codec strength (LZMA-class per-frame coding is 8.6–13.3% smaller at
  the same granularity) and frame independence (−1 to −15% as one
  stream). A bounded native entropy coder for frame programs is the next
  measurable lever, priced by its decode CPU.
- Two of five held-out compressible families never became deltas. Base
  discovery and admission for rebuilt databases and shared libraries now
  bound what any frame-level context can deliver.
- The dictionary encoder allocates a primed writer per evaluation (up to
  1.3 GB transient on M4 tar) and costs 1–5 s per object; pooling and
  cheaper candidate screening are engineering, not research.
- Gains disappear when a survivor is replanned; context that persists
  across retirement needs bases that are themselves retained.

## Completion matrix

| Requirement | Status | Evidence |
| --- | --- | --- |
| DF15 reproduction and audit (A) | Completed | Aligned-dictionary and combined results byte-identical; framing patch equivalent to native `FrameProgram` on 12 configurations; [audit](AUDIT.md). |
| Long-window decomposition (A) | Completed | Codec, frame independence, literal context and match representation separated per family; decodable patch-from measured against the solid estimate. |
| Dictionary selection (B) | Completed, positive | Literal-driven selection 2–3× DF15's centre window; 85–95% of exact-greedy references on text; multi-base and gram ablations. |
| Shared pools, stored vs borrowed (C) | Completed, negative | Group and object sharing lose to per-frame borrowed context; stored literal dictionaries lose everywhere. |
| Restartable solid groups (C) | Completed, negative as a distinct architecture | Same storage/inflation trade as larger frames. |
| CDC record context (D) | Completed, bounded negative | Ceiling 0–4.2% at native chunk sizes, at a second chunk read per read; not implemented. |
| Larger-window codecs (E) | Partially investigated | LZMA/zstd reference controls only; a native long-window entropy coder was not built (gain bound: 8.6–13.3% per frame with LZMA). |
| Joint selection (§10) | Partially investigated | Per-frame exact references and group sharing measured; no global facility-location solver (sharing never paid, so no instance warranted one). |
| Native implementation (D) | Completed | Version-2 envelopes, reader, planner read model, `xd2` fencing, transfer, tier, repair. |
| Framing interaction, span caps (D) | Completed, negative | Span caps do not recover the program-budget read penalty. |
| Independent confirmation (E) | Completed; primary negative, secondary positive | Frozen rules: primary fails storage (2 of 5), `alt` passes all four; 147/147 A/B cells reproduce. |
| Qualification | Completed | Race, fuzz (467,414 inputs), corruption, transfer, tier, repair, affected suites; one defect found and fixed with a regression test. |

Blocked: none. Not attempted: a native long-window or LZMA-class codec
(bounded by reference controls only) and a global joint
dictionary-assignment solver (no sharing configuration paid, so no
instance warranted one). The `dictw`, span-capped and DF15 framing lanes
were run on 4 development families, not all 7.
