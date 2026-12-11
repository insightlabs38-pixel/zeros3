# MA1350: scale and ownership sensitivity of the primary probe

On verified 1,024-record overlapping raw sources, tested about
5%, 12%, 20% and 35% duplicate records, plus random and
reverse-compressibility controls. Compared each sampled
selection with exhaustive production encoding of primary
records. The original mismatched four of 24 source decisions,
all in the 20%-duplicate compressible-shadow lane. The
primary-aligned prototype matched all 24 in this model.

The 20% skew lane's median screening time changed 1.44 → 1.37 ms.
The random control changed 1.16 → 1.27 ms; reverse text also
slowed modestly in this run. This bounds a tradeoff, not a
general sampling speedup. The policy might save a much larger
rewrite near the threshold, but the estimate is conditional
on primaries matching the tier-specific records that must be
carried. A cross-tier check is required before any engine port.
