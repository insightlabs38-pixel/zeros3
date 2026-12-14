# DF95 open research

1. **Read-model recalibration on a multi-corpus panel.** Cold reads on this host are 0.58–0.69× the modeled cost
   (raw/reads-summary.txt). Rank agreement within delta depth classes is weak (Spearman −0.4..0.8), and the depth-2
   residual changes sign between dev and holdout. A refit with the B6 method needs ≥3 independent corpora on one
   storage class (and packblk layouts), plus a plan-level A/B of the refitted weights. That is a model-identity change
   (rgDefaultModel binds the read table key) and belongs with a read-latency batch, not with solver algorithms.
