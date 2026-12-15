# MA3846: skip MRU refresh when verified index is already most recent

On an already verified parsed remote read-index hit, skip the search
and slice movement only when the exact key is already the last entry.
Keep the old forward search for every other key. Preserve both
admission/eviction semantics and byte accounting without cached
protocol or range changes.

The standalone patch preserved verified index order and concurrent
most-recent hits, raw pack and restartable blocked remote exact reads
in ordinary and race. The three completed replay tests per lane were
reused during the focused producer selector repair; independent
producer check, both Linux builds and exact forward/inverse passed.
Earlier MA3816 rejected simply reversing the search after uniform
workloads regressed. This is the most-recent-only option, no blanket
remote latency or speculation recommendation.
