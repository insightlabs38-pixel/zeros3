# LR808: catch the optional-compression fan-out coverage gap

In a same-executable comparison, 36 full native passes produced
the same replacement pack IDs and counters. Signed reads matched
before and during the pass; all 224 objects reopened exactly.
Matched active traces contained 312–313 and 1,224–1,229 planned
arrivals per light and burst pair, respectively.

**No new policy evaluated successfully.** The two-worker option was
never selected in the workload. Our 1 MiB target mostly creates
batches below the 128-record parallel-stage floor, and the current
stage adapter distinguishes only 1 versus the full configured fan-out.
The one narrowed call per active run was not evidence of a changed
compression window. Quiet paired timing already ranged 0.64–1.81×
and active foreground tails included large host outliers. None of
these numbers supports an adaptive-fanout decision.

Re-run with actually wide target packs, an adapter that honors an
intermediate worker count, and counters proving changes inside the
measured compression stage. Sources and baseline scope are in
SOURCES.md. The contiguous gzip pieces reconstruct the complete
paired receipt with `zcat raw/paired.log.[0-9][0-9].gz`.
