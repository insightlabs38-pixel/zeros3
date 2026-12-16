# LR1106: physical layout choice changes with retained-history share
Compute the exact lower envelope of measured compressed ext4 footprint in MA4504/MA4516: (1−p) × current-only allocated bytes + p × retained allocated bytes. Each p is an external scenario weight on these two states, not an inferred property of user usage or a claimed billing model.

For the synthetic append, 4 KiB beats whole segments above a 1.11% retained-state weight. For public ISOLET append, whole wins below 5.69%; 4 KiB wins until 33.76%, then 2 KiB. 1 KiB is dominated for both append fixtures, but becomes best for scattered edits beyond 33.73% synthetic / 25.82% ISOLET in their measured groups. In the single-field public case 4 KiB and whole have identical retained allocation; 4 KiB has the smaller current-only physical allocation. Do not transfer these thresholds to a mixed workload, packed index or cache policy.

This contains no performance/p95, WAN, lifespan, extrapolated cost or automatic default claim. Use it to choose holdout scenarios for a future dynamic layout, not to infer fleet behavior.
