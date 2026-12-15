# History prune memo forget without a copied digest list
The current deferred memo eviction first copies all selected
32-byte digests, even for a cold store with no memo. Read
existing immutable plan entries instead. Separately measure
skipping map cloning when no selected digest is in the
current memo, but retry if a new memo appeared during that
miss scan. Keep eviction of planned versions on partial
failure, unique accounting and CAS publication rules.
Price cold, disjoint, sparse overlap and dense overlap, and
validate an actual temporary history prune plus reopen.
