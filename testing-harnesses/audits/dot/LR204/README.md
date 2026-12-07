# LR204: Price native page-pack compression separately from packing

Repeat LR203 under a new deterministic boundary seed, using identical rows and retention changes in both arms. Seal each generation's new pages as native RAW or ordinary independently DEFLATE-compressed pack records (existing compressor keeps RAW when not beneficial). No dictionary, revised identity or changed reader. Both arms preserve every logical page's digest; 360 native warm walks assert full reconstructed metadata, plus exact pack loader and retirement accounting.

| Shape / leaf target | RAW allocated MB | DEFLATE allocated MB | Last-root cached-handle wall ms RAW / DEFLATE |
|---|---:|---:|---:|
| Compact / 4 KiB | 0.918 | 0.610 | 3.64 / 5.38 |
| Compact / 3 KiB | 0.848 | 0.557 | 3.63 / 5.77 |
| Wide / 4 KiB | 1.430 | 0.610 | 4.30 / 7.89 |
| Wide / 3 KiB | 1.380 | 0.598 | 4.67 / 8.08 |

Compression reduces actual packed file allocation 33.5–57.3% beyond raw packing, but the warmed latest-root walks take 1.48–1.83 times longer and typically lose to individual loose-page reads. Once four roots expire, no entire pack can be removed in either codec arm. Compression shrinks the pinned debt in bytes but does not make it reclaimable. Do not switch ordinary or hot metadata to compressed packs on these results. Evaluate a cold/read-rare policy, lifetime-stratified segment packing and bounded plaintext cache separately.

Reproduce using the MA380 ablation as in LR203. Build zeros3.go lr202_page_geometry_test.go lr204_metadata_pack_codec_test.go once, run -test.v -test.run '^TestLR204NativePageCodec$' with LR204_DEFLATE=0 and again with LR204_DEFLATE=1. These are local warm timings; no actual cold remote, cache RSS, or fsync admission claim.
