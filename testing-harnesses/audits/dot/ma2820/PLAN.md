# MA2820: slice existing ordered compaction rows instead of copying

The three existing pack-batch planning callers sort or group before planning; the builders consume the plan without writing its rows. Test capacity-clipped contiguous slices, retaining the exact target, below-minimum deferred and folded-tail decisions. No change to grouping policy, candidate order, pack boundaries, or selected bytes.

Test the untouched copy planner as oracle over variable sizes and edge boundaries. Price isolated plan allocation and CPU for CDC boundaries from the verified libarchive releases and 65,536 replicated-width candidates. Track retained row slots separately: a view may keep an oversized input alive longer, so bounding cumulative allocation alone does not qualify the change. Require real compact/rebalance/repack regression checks before considering a standalone patch or guarding the spare-capacity case. No runtime claim yet.

The applied lane additionally compacts ordinary loose records from eight
archive-slice objects, independently reopens, deep-verifies, and checks
eight signed 4 KiB ranges per run. Compare complete file identities, pack
bytes, rows and journal. Do not project kernel savings onto applied work.
