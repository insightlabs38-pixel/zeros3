# DF81 ideas (not done)

- **Sampled target probing (Ddelta-style).** `MatchLocal` is the largest trial cost (28% of cold dev CPU, `bestNear` 20%).
  Probing only content-defined target positions, then extending byte-wise, is the Ddelta speed-up, but it is quality-changing:
  it needs regret against full matching per locality, not just envelope bytes.
- **Locality-shared probe results.** The three localities re-probe the same target positions; 23% of probes repeat an
  empty bucket another locality already saw (about 4% of cold CPU). An exact memo has to reproduce per-locality drop order.
- **Calibrated demote screen.** Raw residual-program lengths do not predict which residual frame DEFLATEs smaller (regret
  +0.46 to +0.69% at every band). A literal-entropy or sampled-DEFLATE estimate might; the bar is under 0.1% regret.
- **Index reuse across discovery and trials.** About 22% of cold CPU builds base indexes (warm verify, union verify, trial
  cache). A per-pass index budget shared by verify and trials could skip rebuilds without a persistent index.
