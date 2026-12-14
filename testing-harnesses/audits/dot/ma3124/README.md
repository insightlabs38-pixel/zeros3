# MA3124 — locality-zero optimizer proof-program retention

Exact DF95/96 owner engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`.
This experiment concerns verified locality-zero programs, not first-pass
warm nonzero descriptors or the foreground compiled-program cache.
Three graph arms and three applied archive arms agree in both focused
and race runs; verify pruning, predicted trials, resident-serving cache,
stored outcomes and every reopened current object remain exact.

In the generated graph, compact turns 792,848 charged raw descriptor
bytes into 157,568 compact bytes; the no-retention arm refuses 264
programs and drops that charge. Total allocated bytes move only
123.57 to 121.13 MB (compact) or 122.11 MB (no retention) in the ordinary
run. The race run has different runtime costs. No throughput or RSS
claim: arms were fixed order and no independent low-memory corpus was
replayed here. Hold production policy. The real npm pressure experiment
MA3148 is a separate first-pass study and cannot supply MA3124's proof.
