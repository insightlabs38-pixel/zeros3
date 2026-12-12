# LR572 | Bound memory in one-pass verified raw-index setup

Follow [LR571](../LR571/) using the exact same raw archive pack inputs and verification criteria. Instead of allocating the general pack scrub buffers, stream the native body once, verify header/record/body identities and reuse a scratch buffer sized to the largest actual raw record. Only return the provisional hashes after complete identity proof.

All 12 serialized outputs match the incumbent exactly across both proof grid sizes, three alignments and both real archives. File bytes stay at 1.784–1.788 MB, about half the two-pass baseline. Allocations are 0.263–0.295 MB (rev0) and 0.205–0.237 MB (rev2), versus incumbent 0.244–0.300 MB and 0.309–0.366 MB respectively. In particular, setup no longer has the 1.34–1.41 MB allocation cost of reusing the general scrub as a standalone pass. This is raw-only: keep the incumbent when a pack has a different codec. This does not create a persisted local proof scheme.
