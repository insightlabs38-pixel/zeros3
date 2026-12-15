# MA3421: qualify exact representation identity comparison without a heap buffer

Advance the two isolated comparisons from MA3417, not a typed
manifest format or general uppercase normalization. Measured
comparison loop removed two allocations (128 B) and was about
85→45 ns on this host; no whole verification speed claim.
Keep exact legacy root equality, graph/scan compatibility,
all digest and representation checks, damage detection,
static stamp and both Linux builds.
