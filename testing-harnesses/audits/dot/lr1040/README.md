# LR1040: accounting changes are not density wins at equal heap

[Tanvir and Kesidis, October 2026 preprint](https://arxiv.org/pdf/2610.21035)
compare object-size-aware cache policies across multiple byte budgets
and workloads. Their setting sizes mostly refer to objects, not
the in-heap cost of a parsed filesystem index. [Hombal et al., EuroSys
2026](https://shreesha00.github.io/assets/papers/ldc_eurosys26.pdf)
use online cost/benefit to balance cache coverage and redundant
copies across replicas; here the transferable point is accounting
for what a cache entry displaces, not their RDMA architecture.

Held FIFO/replacement and object identity fixed. Use retained-root
shape measurements from MA4298 as calibrated inputs, one modeled
parsed component competitor, and three deterministic synthetic traces.
Compare incumbent, a conservatively recalibrated root charge alone,
and the exact same recalibrated charge with an oracle hard limit at
incumbent modeled peak heap. Count root hits, parsed hits, modeled
serialized reload bytes and heap independently.

At 96 MiB nominal on the mixed sequence, nominal-only recalibration
looked dominant (1.22 GB → 34.1 MB modeled serialized reload) but
modeled peak heap grew 24.2 → 46.3 MB. Holding peak heap constant
restored the original hits, reload bytes and memory. The root-only
cycle has the same pattern. At 2 MiB nominal, newly eligible scanned
cold roots displaced previously hot parsed entries, 4,594 → zero
parsed hits, even with the equal-heap guard. These are arithmetic
model outcomes, not remote or local I/O measurements, and no paper
speedups were applied to ZeroS3.

Keep current charge and eviction policy. If this is revisited, use
actual competing root and parsed-representation traces and equal
retained heap, not only equal nominal budget. Capacity limits and
entry-type separation are independent of compact offset representation.
