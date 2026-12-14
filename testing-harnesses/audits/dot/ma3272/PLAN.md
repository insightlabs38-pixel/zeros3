# MA3272: A flat authority proof set needs no dependency graph

DF97 orders verified bodies by dependency, even when none of the
records declares a base. Short-circuit only that all-flat set
(including nil records) to existing list order, without allocating
the digest index, wait counters or dependent lists. All declarations,
even outside the live set, force the unchanged graph algorithm.

Compare exact orders for 20 fixture shapes/sizes and the owner's
multi-base/cycle reference tests. Measure up to 262,144 records,
including a single base declaration at the last position as the
worst failed guard, and a layered graph. This isolates controller
memory and CPU, not a whole-command or storage-I/O claim.
