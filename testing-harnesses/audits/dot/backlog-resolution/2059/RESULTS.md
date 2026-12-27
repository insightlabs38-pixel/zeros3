# Accepted independent native patch 444: exact physical Git PACK pre-trailer range

Actual Git2.56.1 SHA-1 and SHA-256 packs for 565 genuine upstream object bodies: no-delta, 207 OFS_DELTA, and 207 REF_DELTA for each hash algorithm. Strict independent Git pack/index/object identities and complete producer-native reconstruction exact. Original test-only unused import failure retained; engine patch unchanged. Exact normal, producer identity, focused race and zero-fuzz replay all pass.

Native parser validates the complete verified recipe/table/physical layout, checks duplicate length consistency, OFS positions, entry count and component geometry before output, retains only overlap descriptors, and uses unchanged exact component verification. Derived checksum trailer intersections and unsupported recipe mode fall back to incumbent whole reconstruction; no manufactured partial trailer. Actual native repOpenRootReader selected-stream output, header/trailing geometry rejection, short writer error, selected-component failure and unrelated component no-read all tested.

Four alternating pairs of eight actual 4KiB ranges per arm/pack, compare filtered *complete verified representation reconstruction* (not ordinary S3 CDC nor end-to-end HTTP) to native selected physical range. Median CPU ms, allocations and actual decoded component bytes per eight-range arm:

| Format/mode | CPU stock→direct ms | Allocation stock→direct B | Decoded bytes stock→direct |
|---|---:|---:|---:|
|SHA1 no-delta|139.927→0.954|91,426,620→1,720,128|27,988,552→275,723|
|SHA1 OFS|96.014→1.418|52,773,252→2,014,224|15,982,088→319,196|
|SHA1 REF|99.785→1.189|53,113,632→1,846,080|16,013,112→333,575|
|SHA256 no-delta|194.723→1.438|91,425,520→1,906,280|27,988,552→301,409|
|SHA256 OFS|83.678→1.055|52,920,020→1,883,376|15,982,128→317,746|
|SHA256 REF|131.213→1.265|53,329,936→2,119,320|16,033,000→343,428|

All 64-range cold/reused panels per native pack also byte-exact. Complete stock full reconstruction uses 4,536 physical records per eight calls, direct 28–35. This is a large exact benefit relative to full representation materialization, not a claim of improvement against existing ordinary CDC reads. The existing authRepBody internal base-reader switch is separate; qualify that independently later rather than silently widening this change. No format, checksum, logical Git delta resolution, or cumulative change.

Exact standalone Git blob 066184f078146c9f4d4352008665a75ae0bbf318, SHA256 1d724e806257530edd320b3f28bea2259763ea15d0dcf2af8e7ff89f9a64d4fc.
