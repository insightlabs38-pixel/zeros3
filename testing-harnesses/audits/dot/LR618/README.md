# LR618: Exact upper bounds before reading similarity runs

Sources opened in full:
- [The abc index (November 2026 preprint)](https://arxiv.org/html/2611.28555v1), §§4.1–4.4 and 6, derives safe local upper bounds, measures metadata, and separates skipped blocks from scoring work.
- [Compact and Efficient Indexes for Learned Sparse Retrieval (October 2026 preprint)](https://arxiv.org/html/2610.12300v1), §§III–IV, reduces block metadata with representatives. Unlike a validated maximum, a representative alone cannot safely reject a ZeroS3 candidate.
- [RangeReduce (ICDE 2026)](https://cs-people.bu.edu/mathan/publications/icde26-kaushik.pdf), §§I, III–V, charges read fan-out and rewrite traffic together. It motivates testing query fan-out, not adopting query-triggered compaction in this study.

ZeroS3 does not have weighted document scoring here. It returns the newest bounded unique catalog IDs and then removes retired IDs. The existing whole-run maximum skips a run only after the pre-retirement window fills. A narrower group maximum can only tighten that upper bound. At maximum less than or equal to the oldest already retained ID, the run can add no new ID to that window, including ties. Separately, an exact occupancy bit can skip a proven empty bucket even without a full window. Metadata is derived only from normal runs whose existing structural, SHA and CRC verification succeeds. No serialized format, policy or correctness guard is changed by the experiment.

Charge bytes retained per run and compare compact summaries to the full directory and on-demand paths. Empty-band hints may do no good when every band is occupied; a bitmap can still help wide sparse distributions, but costs more. A separate analytic bound alone cannot establish a speedup.

The hosted model checked 345,600 deterministic comparisons while
varying duplicates, retirement, run count and the global window.
[MA1941](../MA1941/) verified the stored-run behavior and lost no
answers, but skipped no file reads on its four probe traces.
[MA1942](../MA1942/) independently saw weak ordinal locality when
resolving catalog rows; don't generalize the dense-control win.
