# Authority group audit: reusable patches

Exact ZeroS3 owner pin `690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`,
engine `fdb3c553890488ad1c9da2f38c94a96513e60944`. Published only
on `audit/dot`, not merged to an owner branch. No disk-format change.
Apply a sealed diff to the exact pin with `patch --fuzz=0 -p1`.
If combining independent diffs, regenerate the official source stamp
and rerun focused checks. Do not stack an overlay with its components.

| Recommended first review | Evidence |
|---|---|
| [MA2770 six-change grouped overlay](ma2770/README.md) | 24 exact whole/range and deep-reopen replays, 3.4–6.6% less allocation, no sustained timing loss; signed checks, races and both Linux builds. |
| [MA2771 grouped reload only](ma2771/README.md) | Independent patch. 21–28% less allocation in the placebo-controlled reload study, exact signed/race/build checks. |
| [MA2775 group verifier extents only](ma2775/README.md) | Independent patch. Actual 56,832-frame history used ~15% less shallow and 17% less deep verify allocation. Scope is history-heavy. |
| [MA2782 optional combined verifier](ma2782/README.md) | In place of MA2775. The valid history used 30–35% less allocation; exact light/signed controls, races and both Linux builds passed. |

MA2770 includes [append buffers](ma2748/README.md),
[survivor buffers](ma2749/README.md), [all-live rewrite guard](ma2754/README.md),
[separate index projections](ma2762/README.md) and
[shared append refresh](ma2765/README.md). Use it in place of
those component diffs, not in addition. The standalone refresh
passed 33 process-kill cuts and 288 signed responses.

The actual short-pin all-live case copied 394,800→0 bytes
([MA2761](ma2761/README.md)); retirement still worked with the
same final group sizes. The 155 MB→18 KB suffix result concerns
192 *shared-reader refreshes*, not whole-store open or S3 latency.

[Experiments and rejected changes](AUTH-GROUP-EXPERIMENTS.md) ·
[Reload/verification evidence](AUTH-GROUP-VERIFY-EVIDENCE.md) ·
[Open directions](AG-FOLLOWUP-EVIDENCE.md).

Current caution: the combined decoder reuse diagnostic saves more
on large histories but failed the whole-verification light holdout
([MA2776](ma2776/README.md)). Keep the extent-only choice.
