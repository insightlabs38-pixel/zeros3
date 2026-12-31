# DF241 lab: expectations fixed before the lab ran (2026-12-31)

Data: the last 14 sdists of pip (25.1 .. 26.3.1) and of setuptools (80.7.0 .. 84.2.1) from PyPI (code/fetch.py), with their upload
times as the generations' times. One store, warm and cold tiers in its directory:
- tree P: pip, one generation per release; tree S: setuptools, owned by "ci", captured at its 5th release; tree B: a fork of P at
  its 7th release with 3 generations of its own (closures overlap P's); volume V: the uncompressed pip tar of each release at
  offset 0; bucket "dist": each sdist overwritten under one key per family (versions), with transition rules.
- Rules at 2026-12-31: trees 90 days with 2 newer kept; owner ci 30 days with 1; volumes 60 days, none newer.

Expectations (each is judged pass or miss in the report):
E1 Every generation that the plan ends is gone after the run, every other one is there (directory listing, code/verify.py).
E2 No held generation (capture, branch base) is removed; the plan names each with its reason.
E3 The plan's released unique bytes equal what the closures of all generations give (Go, independent of the usage scan).
E4 After gc and repack, the store's allocated bytes fell by at least the plan's released local bytes and by at most released local +
   coding + 5% of the store (framing, indexes, journal).
E5 Every generation left of P and S exports byte for byte as its release's archive unpacks (code/verify.py, Python tarfile).
E6 Operator actions: the rules take 3 commands (put, plan, run) plus gc and repack whatever the number of roots; the incumbent
   (`retain -keep N` per root, with a listing per root to choose N, and `usage` before for the bytes) takes 2 per root + 3.
E7 The incumbent reaches the same set of generations (same holds) and, before it runs, has no figure of what it releases.
E8 Transitions: after `tier rebalance` on the day after, the cold tier holds at least the bytes of the objects and versions that
   the plan's classes count as GLACIER_IR, less what they share with hot roots.
