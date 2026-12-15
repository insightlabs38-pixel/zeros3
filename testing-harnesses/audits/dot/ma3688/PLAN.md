# MA3688: page-cache pressure control for dense prune reservation

The normal-cache 8,320-row rehearsal showed a material dense
plan allocation reduction. Now test the reservation versus
the exact same projected planner when a larger persisted
history doesn't fit in the page cache. Build 65,536 retained
versions for regular pricing and a smaller identical-shape
fixture for race. Run two stock controls and the reserve arm
with fresh 0/1/16 MiB page caches and exact ordered plans.
Capture generation page reads separately from wall time and
Go allocation. A page read is not a disk I/O measurement.
Keep the source journal read-only and check exact bytes.

Stage heavy seed trees separately and publish their journal
digests. A timed arm uses a verified clone, never the seed
directory itself. Compile and measurement have independent
verified markers so interruption doesn't repeat finished
setup on a retained workspace.
