# MA2403: qualify the contiguous optimizer partition lists

MA2400's ordered contiguous member array cut allocator bytes in every isolated partition lane and preserved exact membership/order, option behavior, and signed range reads. Remove the experimental selector and map-root sort. Preserve ascending roots and members, empty/nil behavior, and exact-capacity subslices so an append cannot overwrite a neighboring partition. Compare the standalone engine with the uncopied source's stock partition procedure and independent BFS for small graphs, include the genuine engine's signed range and exact optimizer outcome controls, race checks and both Linux builds. No storage format, candidate policy or solver change.


## Result

Producer-stamped source blob `1688e1f611eea7634b3d260c4134af0422eaff40` on integrated DF84/85. The patch reapplied exactly. Four focused checks passed including stock procedure/BFS agreement, compiled signed range replay, and exact optimize outcomes. Two race checks passed and both CGO-free Linux builds succeeded. Existing member and partition ordering, reverse lookup, empty result, and joint-placement order stayed exact.

The allocation measurements remain MA2400's scope: partition construction, not whole-optimizer memory or throughput. This clean patch does not include partition-local solver snapshots, candidate pruning, new formats, or policy changes.
