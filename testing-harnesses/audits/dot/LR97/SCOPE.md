# LR97: bound proof concurrency across simultaneous V4 opens

After MA159, test whether a bounded producer/validator queue per
generation is sufficient under many concurrent SharedOpen operations
or whether an extra global budget pays. Fused proof must still hash
every authenticated byte and validate every page/row independently.
No cross-open reuse based on inode/mtime or a matching stored hash.

Read recent primary systems papers on scans, bounded pipelines and
checkpoint control/data separation. Compare queue depth, global
credits, and sequential fallback at oversubscription, measuring batch
wall, p95 per open, CPU/time, cumulative allocation and live heap.
Use multiple unrelated generation objects and vary size/GOMAXPROCS.
Exercise an exact failure alongside valid concurrent reads; keep
existing adoption/refusal. Negative results still record where adding
shared state or serialization does not pay.
