# F40 ideas outside this audit's scope

- Placement observer cost (not F40's change): `MaintOptions.Placement` passes a root observer to the mark, which
  drops the DF49 live graph and forces a full scan every pass (express: mark CPU 3.0 s -> 10.8 s with an observer).
  A graph-side tier summary would let placement keep the delta mark. Owner: the tier/placement line (DF116/DF122).
- Remote-tier pricing: F40 scores local allocation only. Whole-pack death matters more where reclaim means
  remote GET + PUT per pack (F36's model); re-run the frontier with remote prices before closing the question there.
- MaxLivePercent default: held-out frontiers show 60-75 dominating 50 for keep-last software histories
  (requests 0.90x byte-hours at 1.10x writes at 75). Choosing a default is a scheduling/policy decision for DF117.
