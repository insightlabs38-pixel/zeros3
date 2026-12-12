# MA1932: Qualify the combined DF79 similarity metadata patch

Apply the single patch to exact DF79 close
`22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1` (engine blob in receipt).
It combines [MA1911](../MA1911/) tombstone read/write,
[MA1917](../MA1917/) catalog reuse, [MA1922](../MA1922/) catalog
verification and [MA1931](../MA1931/) posting-run scratch. Do not
stack the individual patches on this bundle. This is not a sketch
patch, format change, or new cache policy.

The original producer sums are unchanged and the combined patch
reconstructs the qualified engine with zero fuzz. Validation checks
exact retired and retained rows, hardlinks, catalog and posting
digests, identical query answers and resident-directory limits,
refresh, compaction and publication recovery. The paired benchmark
claims in the four cited studies are not additive: this run
qualifies coexistence, not combined speed. Eleven focused tests
and ten race tests passed, with Linux amd64 and arm64 builds.
Arm64 was cross-compiled, not executed.
