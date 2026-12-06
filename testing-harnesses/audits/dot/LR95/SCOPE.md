# LR95: whether a slow verified leader justifies a hedge

MA157 exact sharing removed redundant decode work even when the wire
request count was unchanged. Test slow leader tails with one strictly
bounded alternative, not a return to unrestricted fanout. Read
primary storage papers (Fast ACS and FAST 2026 cache/resource work),
current cache-load-through implementations, and both positive/negative
admission cases. Measure flat case, shared network-side delay, private
decode/loader delay, and primary failure separately. A duplicated reader
must technically perform the same immutable metadata and digest checks;
errors remain uncached. Treat model-only speedups as synthetic. If
existing remote page sharing makes the delay common to both readers,
prefer no hedge unless the native evidence justifies its cost.
