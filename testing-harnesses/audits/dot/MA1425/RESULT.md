# MA1425: graph-only invalidation did not cover the target prune transition

The scratch candidate tried to invalidate old and new physical-copy memos from exact live-graph transitions. On full usage fallback it conservatively dropped partial memo entries. Across the real history-prune panel, candidate selections and exact data agreed with forced fresh sampling in each worked fixture, and 14 unchanged graph controls reused the memo. But **zero changed-prune cases established the incremental invalidation witness**. The final assertion failed, correctly withholding qualification. Do not label these fallback results a validated graph fix.

This identifies an architectural boundary: a changed history mark can reach the fallback where the proposed fast invalidator has no evidence. [MA1427](../MA1427/RESULT.md) then demonstrated why clearing every partial memo on every such mark is insufficient. A narrower durable prune watermark and a separate graph-supported transition control are under investigation. No engine patch selected from this experiment.

The original failure receipt is retained as base64+gzip; use `base64 -d attempted.log.gz.b64 | gzip -d`. Do not replay all earlier cases just to reconstruct this result.
