# No-index alternative: keep commit order, isolate point readers
The live multipart create, abort and complete map operations
already take commitMu. The bulk map replacement/record-apply
paths are reached from Store opening, including the shared
journal extension before open returns. Test dropping only
Store.mu for the wide read-only membership scan while still
holding commitMu. Do not change how commit order rejects late
mutations, when the bucket is deleted, or how uploads are stored.

A deterministic paused-scan cut requires a real point read to pass
the detached path, while a late multipart create remains blocked
and subsequently sees the deletion. Fixed signed cohorts price
HEAD and DELETE separately at 4,096 and 65,536 injected foreign
rows. Use as a fairness alternative to MA3516, not an assumed
throughput optimization; lock topology must be independently
reviewed before clean qualification.
