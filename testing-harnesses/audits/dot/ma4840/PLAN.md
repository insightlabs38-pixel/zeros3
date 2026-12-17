# MA4840: one bounded scratch for a warm snapshot catalog pass
A per-snapshot warm memo still hashes the descriptor through a 256 KiB buffer
and allocates 64 KiB+1 for paged reauthentication, even with shared pages.
Test one lazy, scan-local scratch and reuse its bounded prefix for the
page walk. No verification reuse across requests, no change to checked
sets, failure ordering, signed output or `hashBoundedFile`'s callers.
Use exact stock and duplicate-stock controls on 96 warm legacy, shared
paged, and disjoint paged snapshots, plus the existing DF89 memo and DF93
roots regressions. Separate allocation, median time, and actual scan size.
