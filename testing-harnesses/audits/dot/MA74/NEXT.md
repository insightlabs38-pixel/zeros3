# What follows

- MA75: resume at DF39 106991 (sibling model-header delta format and remaining
  ZN7 internals); recheck latest explicitly closed research base. Avoid
  redoing MA73's generic window probes: qualify consequences in actual
  NUMCORE readers and ZN7 block boundaries, not merely shared helper copies.
- Cold grid is a valid local fast path with no format effect. To decide which
  hot quantizer to optimize further, profile actual model-serving paths with
  independent decoder qualification before specializing FMA loops.
- Matrix follow-up: quantify the effect of inputs with long duplicate prefixes
  followed by distinct names, or valid unweighted vectors sharing large backing
  arrays. Keep a cap/heuristic as an allocation hint only.
