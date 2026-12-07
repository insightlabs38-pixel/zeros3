# MA265: serialize large joined-ingest manifests only once

**PROMISING, narrow and unselected.** A small body can reach the segment write path with a manifest larger than the 64 KiB inline limit. Source review traced the actual signed path: header metadata is incorporated after body ingest chooses its sink. The larger body-derived chunk lists cannot hit this branch on ordinary small bodies. A wide user metadata value can, within ZeroS3's request header limit. This test does not assume that such headers are representative of S3 deployments.

Old fallback flushes pending chunks, then calls the ordinary publisher, repeating the just-completed encoding and SHA. The preview passes the identical owned byte slice and already computed digest to the same durable publisher. It preserves chunk flush, full file sync, rename, directory sync, pinning, maintenance touch and final root journal ordering. Does not widen inlining, alter visibility, or claim fewer durable writes.

| Metadata value | JSON wall / old; A/A | Binary wall / old; A/A |
|---|---:|---:|
| 8 KiB inline control | 1.046×; .947× | 1.110×; .953× |
| 72 KiB spill | .879×; .987× | .963×; .973× |
| 256 KiB spill | .815×; 1.040× | .944×; 1.032× |

At 256 KiB cumulative heap was 12.08→7.97 MB JSON and 6.44→5.08 MB binary. Timed setup starts before native staged ingest and includes disk, GC, raw reread and check; do not interpret binary timing as pure serialization gain. Signed local round-trips in both encodings covered inline/spill, exact manifest SHA, metadata, reopened GET and deep Verify. Correctness is bounded to exercised paths. Keep patch for later reuse; insufficient workload breadth or control stability to select by default.
