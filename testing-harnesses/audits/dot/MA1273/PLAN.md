# MA1273: qualify candidate that clips only short scan slabs

Keep a stricter alternative to MA1236: only <=512 KiB payloads can
select the two smaller pools, and use an available original full slab
before allocating from a new class. Mid/wide scans, origin geometry,
active charge, fallback and verification remain unchanged. Validate
explicit class boundaries, actual clipped and full cases, exact signed
recall and deep verify, race and portable builds. Benchmarks characterize
a short-roster benefit with a mixed startup allocation tradeoff. This
is a separate port candidate, not a default recommendation.
