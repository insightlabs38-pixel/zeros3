# MA3022 · Exact single-digest path wins its intended niche

For 16,384 equal rows naming one digest, CPU fell to 0.127×
fused stock in all eight pairs (A/A 1.046×). Allocation fell
from 27.97 MB to 4.6 KB across 32 comparisons per capture.
The branch still compares every ordered row and preserves
the full identity and occurrence accounting. No short hash or
probabilistic witness decides the result.

All 240 math comparisons, 18 signed archive pairs and the
independent diff/concurrency oracles passed. Equal-unique
and the late phase control did not clear timing relative to
A/A, so do not route every equal list through the extra
digest comparison. MA3024 tests a bounded endpoint witness
that can reject those common nonqualifying lists immediately.
