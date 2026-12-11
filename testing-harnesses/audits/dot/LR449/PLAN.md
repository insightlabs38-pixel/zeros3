# LR449: measured native plan geometry before adaptive request budgets
Review recent request coalescers and model only whole, valid ZeroS3
bundle intervals measured by MA1202. Minimize transferred bytes for
each feasible count of GETs, given the incumbent piece cap and either
zero or bounded extra gaps. This is an offline partition bound, not a
latency or cache simulator. Compare with actual MA1202 GET/byte counts
and pursue adaptive setup amortization only if a robust Pareto spine
remains after aligned zero-gap coalescing.
