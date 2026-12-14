# MA3289: Locate the allocations left after flat proof scheduling

MA3279 found a consistent but modest 3.7% allocation win through the
actual deep-proof phase. Before proposing another patch, profile one
real 4,096-pin and migrated-history pass on both exact binaries, with
normal tested proof results intact. Separate sampled allocation sites
from process RSS and elapsed time. Investigate the existing resolver
and piece memo state rather than bypassing record or SHA checks.
