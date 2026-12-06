# LR144: A guarded 12-bit partition reduces large exact digest sort work

**PROMISING for large canonical bundle plans.** Bucket the first
12 bits in place, then sort each bucket by the complete SHA-256
order. Small, apparently ordered or highly skewed inputs retain the
incumbent. Add no external dependency; do not change any digest
comparison or duplicate-length check into an approximate equality.

| 262,144 records, two payload seeds | Guarded 12-bit / stock time |
|---|---:|
| Random digest order | .352–.361× |
| Partially ordered 2,048-row runs | .420–.424× |
| 80% share the same first byte | .549–.575× |
| 192 repeated keys | .254–.432× |
| Presorted or reverse | .925–1.037× |

Raw full-digest comparison benefits from incumbent order detection:
unconditional first-byte partition was 10.4–10.5× slower on reverse.
The guard rules out that control regression. Out-of-place scatter
needs about 9.44 MB of row scratch at 262,144; no observed per-call
row-heap allocation for the partitioning arm. The initial lab still
uses bounded count arrays on the stack, not "zero memory."

1,080 cases across 18 size/layout conditions, six strategies and
two independent input payloads. Each case matches the entire ordered
descriptor vector and canonical unique hash of the incumbent. Real
source/ELF bytes seed the hashes; distributions are synthetic. Timing
is sort-only, not the full bundle reader, a parallel scaling claim, or
cross-machine result.

Four primary full texts informed the shape, comparator/count cost
and stack controls. Their hardware and algorithm results are not
these measurements. Next native audit should separate the guard
wrapper from the fixed-array worker so tiny bundles do not pay
for a grown stack. Test exact full/delta read/publication behavior
before selecting a patch.

[Sources](SOURCES.md) · [Reproduce](REPRODUCE.md)
