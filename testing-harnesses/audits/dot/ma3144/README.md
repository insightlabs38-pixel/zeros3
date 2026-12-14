# MA3144 — direct output for whole authoritative source reads

Exact DF95/96 owner; experiment only. Preserve the initial primed piece,
per-frame and final digests, fallback, and serving readers. For the
remaining whole authoritative pieces the synchronous reader is offered the
next bounded region of the final output. The plain path is not modified.

All 14 materializations matched in ordinary and race phases (XD,
segmented windowed, and plain), twice alongside the existing DF42
serving and DF96 cache behavior controls. A ~3.15 MB windowed object
skipped ~2.88 MB of staging copies; ~262 KB were still copied. The first
scratch allocation remains. These are measured copy bytes, not RSS or
an elapsed-time or throughput result. MA3156 runs two actual release
histories against an identical-code timing control before any seal.
