# MA4446: clean quiet resident append invalidation
Retention conditions are intentionally narrow: immutable prefix, actual
append, resident locators before/after, same quiet graph, no prior/current
transients, no retirement, no independent verification override. Exact
full physical class maps. A redundant append classifies one new pack
rather than 25; first target availability still reclassifies three packs
rather than all 26. In five ordinary paired replays of 20 complete
classification calls on this repeated duplicate fixture, allocations
5.57 MB to 0.47 MB, median elapsed 6.03 to 0.45 ms. Race, clean one
producer stamp, both Linux builds and exact inverse. No prevalence,
disk-locator, active-graph, or full-maintenance speed claim. Standalone
relative to MA4436 and the resident flags patch.
