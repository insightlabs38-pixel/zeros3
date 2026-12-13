# MA2774: branchless locator bound test against exact owner

Owner/placebo share the byte-identical owner executable. P20
uses the 20-byte block with a first-bucket branch. P24 uses a
zero sentinel and 17 offsets in a 24-byte block. All 96 native
replays matched descriptor digests and row counts. Pack and
locator files stayed byte-identical before and after.

P24 cut retained run-index estimates about 20% at both native
sizes, with open allocations +0.8–1.4%. It passed the preregistered
performance gate, not a speedup across all lanes:

- P20 failed with 1.108× batch CPU in the large 30%-hit mix
  (9/12 losses, placebo near stock).
- P24 in that same mix was 1.081× batch CPU, 8/12 losses,
  but 0.982× elapsed. Modest all-miss point CPU had a similar
  adverse movement in the exact owner placebo.
- P24 was faster in some large point lanes. Do not market that as
  a universal gain or an observed disk reduction.

Retain P24 for memory-oriented qualification on a source-derived
holdout. Leave P20 unselected; keep exact dense fallback for
small or overfull runs. No production patch in this experiment.
