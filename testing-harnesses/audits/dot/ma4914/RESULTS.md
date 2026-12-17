# MA4914: folded-history counting preserves exact stats

Captured a real reopened namespace checkpoint with 288 current keys and 2,305 retained versions. The normal and race probes matched the entire stats JSON on whole-store, prefix, exact key, empty and absent scopes. Every selected folded row, even a nonmatching one, was fully decoded and checked. The streaming control removed top-level roster allocation; the projected arm also avoided allocating per-version result objects and slices for the stats totals pass.

Whole-store normal allocations moved 6.062→5.697→5.309 MB; race 6.357→5.980→5.593 MB. All five pairs beat both stock allocation controls at each timed scope. Whole-store ordinary CPU had four paired wins for the projected arm, but point/race timing was mixed. These are whole-process totals on this fixture, not live heap or a broad throughput result.

The prototype's duplicate grammar is not a production candidate. Advance an isolated shared-parser holdout: ordinary typed history decode must preserve error strings and allocation behavior, not merely projected stats output. Keep view order, storage format, mount, and reachability checks identical.
