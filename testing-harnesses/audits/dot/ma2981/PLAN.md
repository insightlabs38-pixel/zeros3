# MA2981 · Does the path improvement survive complete scheduled maintenance?

Use the pinned DF92 lab's authority-body seeding helper and its
20k-architecture fixture pattern, scaled to 6,000 actual objects
for the Dot machine. Clone the same immutable store for both
candidate and pair-balanced A/A. Compare warm quiet and real
history-prune reclaim passes through maintainOnline, not only
looseDead or looseList. Signs check retained objects, and the
reported graph/inventory mode, observed deletes and reclaim
counts must match. No network, SSD cold-cache, or application
tail-latency claim. MA2979 must already be qualified.
