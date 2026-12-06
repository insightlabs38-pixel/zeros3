- Even a perfectly exact binary query reducing per-hit cost by two thirds is
  not useful unless the same immutable target data are probed enough times.
  Preserve borrowed key/shared reachability costs in any future design.
- The flat-slot model was smallest in isolation. Native direct build
  experiments still needed the exact hex summaries, and projected modes
  required the existing canonical map to stay live during planning.
- Independent request-size proof gains in LR91 and duplicate index scan
  removal in MA152 were much larger than this remaining micro-hot spot.
  No default representation or encoder change is recommended.
