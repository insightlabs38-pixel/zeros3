# F24-I003 paged ordinary direct spill follow-up
Expand 1005 only to healthy ordinary current/history/snapshot roots with actual paged manifest bodies mixed with unpaged. Stream verified list nodes and leaf digest/length rows directly from native walkers, retaining no complete per-manifest row array for paged manifests. Compare every resulting digest and length to the complete native table including list nodes, and actual deep qualification before measurement. Test-only; no change to format, proof, GC or authority.

## Result
# 1007 — ordinary paged direct spill, actual native comparison

Exact DF171 owner. Healthy current/history/snapshot fixture: six actual paged 64 MiB manifest bodies mixed with ordinary 16 KiB bodies, all native deep verified. Direct producer streamed verified native nodes and leaf digest/length rows; did not need full paged chunk array. All nine trials matched the complete native digest/length table, including 18 unique real list nodes. Direct walk visited 84 nodes, emitted 4,443 total references, resolved 112 unique digests; identical final SHA256 across trials.

| Buffer rows | Scratch writes | Passes | Direct median wall | Native median wall | Direct allocation | Native allocation |
|---:|---:|---:|---:|---:|---:|---:|
|64|198,800 B|3|5.65 ms|0.466 ms|4.42 MB|0.425 MB|
|256|59,080 B|2|2.21 ms|0.649 ms|1.24 MB|0.425 MB|
|1024|18,600 B|1|1.68 ms|0.607 ms|0.371 MB|0.425 MB|

Native DF170 already deduplicates shared list node visits and has substantially lower CPU/wall overhead at this high-sharing geometry; even the best spill cap is about 2.76x slower, although cumulative allocation falls 12.5%. These are whole measured passes in same store, not workload-scale peak RSS and not equivalent scope outside ordinary roots. Do not adopt direct spilling as default. F24-I003 remains a viable large cardinality memory-pressure direction; a more direct exact ordinal producer or native level-aware deduplicated visit is preferable for this geometry.

## Related research and next discriminating comparison
Douglis et al., [The Logic of Physical Garbage Collection in Deduplicating Storage, FAST 2017](https://files.usenix.org/s3fs-public/cdn/fast17-douglis.pdf), §3.2 and §3.4, use physical-order metadata scans and a static perfect-hash vector to avoid repeated logical traversals in high-dedup stores. Their experiments show that the added analysis work is not uniformly worthwhile. ZeroS3 already has an exact primary locator; an ordinal marker built directly from a held locator snapshot could avoid a whole digest table in a read-only reference while retaining full digest identity. Prior unit 138 used the complete native table before building bits, so it did not answer the direct-producer question. No sampled proof, new hash authority, garbage collection, or persistent metadata changes are proposed here. Fu et al., [Accelerating Restore and Garbage Collection, ATC 2014](https://files.usenix.org/s3fs-public/cdn/atc14-paper-fu_min.pdf), couples layout and coarse container marks. That differs from ZeroS3's exact per-record report and does not justify replacing it.
