# MA2815: dense signed publication on reopened locator runs

Restored all 35 original archive-derived pack and locator files by
SHA-256, then verified they stayed unchanged. Native fixture: 131,072
records, three locator runs and 98,304 persisted rows. Six counterbalanced
repetitions compared the exact owner, identical-binary placebo, broad
scratch and singleton-scoped scratch at each 65,536-row hit rate.
All 72 files and 864 signed responses were exact within their cells,
including 12 independent deep replay checks.

| Lookup hits | Broad allocated bytes | Scoped allocated bytes | Scoped CPU |
|---|---:|---:|---:|
| None | unchanged | unchanged | 1.025× |
| 30% | −6.7% | −6.3% | 1.006× |
| All | −12.3% | −12.1% | 0.972× |

The scoped variant saved about 0.83 MB at 30% and 3.02 MB at full hits.
Repeatable allocation savings did not establish a CPU benefit. Broad
scratch slowed the mixed case (1.079× CPU, 5/6 slower). Keep only scoped
scratch as a bulk/high-hit memory candidate; do not promote either to a
general default. This density is not ordinary upload geometry. The
[reappliable candidate](singleton-scratch.candidate.patch) is the
diagnostic engine used in the trial, not a producer-stamped release patch.
