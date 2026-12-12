# DF79 audit handoff: ready-to-review, format-preserving patches

Pinned source: `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1` / engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. These remain independent patches published on the audit branch, not applied to the development branch.

1. [MA1748: fit-aware decoded-cache admission](MA1748/RESULT.md). Write-free change: preserve cache warmup for admissible chunks; avoid a hopeless whole-chunk read or copy when it cannot fit. Under 1 MiB, repeated 4 KiB file bytes fell 62–71%; file calls are not physical I/O. Real GO fixtures and a local authenticated mock remote confirmed the intended route.
2. [MA1745: remote read-index portfolio](MA1745/RESULT.md). One patch combines exact raw index construction in a bounded pass, compact metadata and a constant-time cache LRU. It targets the remote index ZeroS3 already uses; no persistent local proof cache.
3. [MA1744: binary authority liveness marking](MA1744/RESULT.md). No authority-piece hex round trip when there is no observer; no claim of lower wall time. The earlier 192-pin fixture allocated 14% fewer bytes; the final patch separately passed healthy full-report, production lifecycle and race checks on DF79.

4. [MA1751: single-snapshot authority inventory](MA1751/RESULT.md). Reuse the deciding group index under a read lock, then sort outside it. Grouped-only inventory allocation fell 88–90%; grouped and mixed whole marks with MA1744 fell 8.4% and 6.9% in [MA1752](MA1752/RESULT.md). The whole-mark numbers do not include physical data reclamation.
5. [MA1753: closure-only copy/restore availability](MA1753/RESULT.md). Eliminates unrelated inventory construction during a one-body availability check. [MA1750](MA1750/RESULT.md) measured 5.43→0.35 ms per 12 availability checks in one larger fixture; this is not a full copy/restore latency claim.

All five leave formats, verifier decisions, and source producer checksum tables unchanged. Each was independently re-stamped and tested. If combining them, combine the logic/test edits and regenerate the producer source stamp once for the actual target; don't stack the independent stamp hunks. Re-run the affected focused and race checks after integration.

Do not enable blanket preference for local read proofs: [LR577](LR577/RESULT.md) cut tight-cache reads but prevented the roomy cache from warming. [MA1747](MA1747/RESULT.md) separately measured an authority inventory option; allocation and wall-time effects are specific to that phase and do not predict full GC.
