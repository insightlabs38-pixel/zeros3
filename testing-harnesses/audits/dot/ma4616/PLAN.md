# MA4616: measure the clustered-versus-scattered packed repair tail
On ext4 with genuine native manifest records and 16 physical packs,
price the same 16 or 256 retained identities under clustered and
scattered placement. Compare actual loose allocations, retained
unrewritten pack allocation, and new compacted survivor packs.
Hash every survivor in its old layout and its new layout before
reporting; pricing old-pack eligibility is simulated, not an
engine GC operation. Preserve copy-before-delete cost.
