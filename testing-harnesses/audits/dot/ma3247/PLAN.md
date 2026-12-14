# MA3247: Bound reusable sorted IDs to one reachability scan

MA3240 made full multipart marking single-decode. The remaining
ordered part scan allocates a new integer slice per session. Test one
reusable buffer across sequential merge blocks for up to 1,024 IDs;
higher widths keep stock sorting and cannot enlarge the reusable
buffer. Preserve numerical traversal, error order, callback ordering
and contents even when a wide session interrupts small sessions.
Measure exact-source fast-mark control, candidate and duplicate, both
normal and race. No production routing or unordered traversal.
