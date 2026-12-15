# MA3628: clean prune memo eviction from existing plan rows
Only the one current prune caller changes. Avoids rebuilding
a selected digest list and skips copying a disjoint memo only
when the observed generation is still current. An overlapping
memo still receives an immutable copy, exact same cost and
duplicate handling. Error-path planned eviction, hash
validation, journal order and format unchanged.

Eight ordinary and seven runtime race groups plus current
producer, exact forward/inverse, Linux amd64/arm64. Native
prune/reopen, cached exact digest selection, real memo mark
oracle, snapshot roots, replay, and crash controls passed.
MA3618 reports eight-call pressure metrics separately;
this does not claim broader prune wall time or saved disk.
