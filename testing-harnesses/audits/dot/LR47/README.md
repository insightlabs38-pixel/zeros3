# LR47: rank is not a storage admission rule

**Verdict: PARTIAL.** Keep the two-byte factor candidate and the measured
byte gate for targeted follow-up. Do not use a spectrum or a sparse reader
as a general admission rule.

Closed DF40 is the tested engine. We reviewed eight full primary papers,
then pinned ten fresh checkpoints: Ai2's November Olmicro release, including
Gated DeltaNet, full attention and three stages; and OLMo-2-1B RLVR across
four checkpoints. Disjoint fit, withheld, validation and larger lanes use
only public slices. [Sources and scope](SOURCES.md).

## Exact archive pricing

| Comparison | Result |
|---|---|
| Original Olmicro holdout, 40 cells across two window geometries | The measured portfolio saved just 29,222 / 12,513,538 B (0.23%) against stock. Most were ties; the small positive cases combined an affine or known-base identity choice. Stock optional structure did nothing on these cells. |
| Original OLMo 2 pair holdout, 24 cells | Four-byte rank1 improved one real attention case at both window sizes. The 32K-word lane fell 74,747 → 69,279 B, including 8,713 B factors. The stock spectral gate was negative. |
| Fresh disjoint OLMo 2 validation, 24 cells | Two-byte rank1 passed the four-window byte screen on six cells; all were profitable and no >1%/256 B profitable member of that candidate was missed. Those six removed 107,438 B against the identity-reference control. The complete measured portfolio was 1,220,440 → 1,113,002 B (8.80%). |
| Larger untouched OLMo attention, 512×2,048, six cells | Native optional structure already helped, unlike on the small rows. Best actual compact factors improved 2,190,421 → 2,100,615 B (4.10%) on top. Rank4 won the first adjacent pair; rank1 won the other two. |
| Four-window estimator limits | A cheap scout vector incorrectly proposed four Olmicro MLP candidates, losing 21,629 B total. A single favorable window dominated. Dropping the highest sample removed those false positives on the same validation panel, and still admitted rank1 in all six larger untouched OLMo cases. Not a general-purpose estimate. |

Every portfolio member was emitted by the native encoder with its actual
directory, compacted base references and full parameter representation.
Every candidate passed independent native whole decode and three fresh
range reads. Affine/low-rank prediction can be approximate internally;
the residual restores every original byte. These are genuine sampled
tensor slices, not whole-model compression ratios or model quality.

## Applied to real stores

We ingested three 512×2,048 OLMo pairs into six independent scratch stores.
Both trial arms used normal DF40 admission, retention, GC, repack, compact,
and deep verification; only the experimental predictor differed. The
three chosen ranks (4, 1, 1) came from the previously measured larger
portfolio, so this is an application check, not a blind rank-selection result.

* The native ZN7 records totaled **1,391,437 → 1,048,930 B** (−24.62%).
* Complete post-reclaim store files, including retained bases and metadata,
  totaled **7,726,660 → 7,381,502 B** (−4.47%).
* Allocated bytes fell **7,815,168 → 7,471,104 B** (−4.40%). Checkpoint
  matrix bytes and 36 signed whole and range requests across six reopened stores matched.

## The authenticated reader boundary

On the real OLMo attention fixture, the packed CDC full pair read requested
1.049 MB of pack bytes. A low-rank grid requested only 393,216 tensor B,
yet made 32 pack reads totaling 2.099 MB. Clustered rows helped in that
lane, but including the existing affine probe touched the whole input.
After native authority migration the same OLMo target really used ZN7.
Fresh authority contexts accounting for verified CAS pieces read 1.123 MB
for both the full and grid lanes; coalesced low-rank-only bands still read
1.077 MB. Cache-layer counters are reported separately, not summed as if
they represented the same layer or physical disk misses.

[Reproduction](REPRO.md) · [References](SOURCES.md) ·
[Next](NEXT.md) · [Summary table](raw/summary.tsv)
