# 217: native snapshot cache tags under history retirement

**Partly resolved upstream; held specific pinned-root cache lifecycle.** D50-I6 requested snapshot/replica-internal read tags. Exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. SnapshotOpenFile now passes the verified retained descriptor's exact manifest digest to newServedManifest, so existing native chunk-cache tag machinery covers these actual reads. Do not repeat this implementation.

Actual native owned snapshot with real1MiB object, four repeated reads per stage, either controlled chunk-cache-only or native default window/chunk caches. Snapshot descriptor root SHA and every returned byte verified. An unrelated namespace history prune leaves pinned unchanged source tag intact; then overwrite and prune the snapshot key's own old namespace root while the exact snapshot remains. Native current retirement semantics deliberately conservative, not altered.

| Stage | Native tag entries | Tagged bytes | Hits | Misses | Admissions |
|---|---:|---:|---:|---:|---:|
| initial warm, both | 5 | 1049216 | 10 | 2 | 5 |
| unrelated prune, both | 5 | 1049216 | 20 | 0 | 0 |
| snapshot-pinned but own namespace old root pruned, both | 0 | 0 | 0 | 4 | 0 |

Two precise purges; no wholesale purge. All actual returned bytes remain exactly the original snapshot, and deep verify passes. Native normal snapshot caching across unrelated prunes therefore already works. A root pinned only by snapshot after namespace retirement is deliberately refused cache re-admission by existing retire log, even though read stays valid; do not override it or weaken absence/expiry/generation fences. A fully scoped retained-root cache-lifetime mechanism would need independent liveness/invalidation across snapshot delete and rotation, and real workload benefit. Replica-internal protocol reads are not claimed qualified by these local SnapshotOpenFile tests.

Reproduce on exact native owner engine with supplied ordinary native object put helper and test. Run TestBacklogSnapshot217CacheTags, CLDR corpus root via ZEROS3_LZRC131_ROOT. Raw receipt retained, no native source change.
