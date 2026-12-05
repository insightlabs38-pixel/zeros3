# LR42: Exact seeks into ZIP DEFLATE output

**Verdict: EFFECTIVE for no-format stored-block ranges; PROMISING for a tagged ZIP seek prototype.** The contract is the original ZIP bytes, not just equivalent decompressed contents. Neither change is deployed.

| Native 4 KiB result | Stock plaintext read | Candidate plaintext read | Internal recipe delta |
|---|---:|---:|---:|
| 2 MiB JSON, explicit header checkpoint | 2,097,152 B | 171,799 B | +814 B |
| ZeroS3 source holdout, explicit header checkpoint | 4,530,761 B | 155,948 B | +4,110 B |
| A 2 MiB all-stored DEFLATE member, direct layout | 2,097,152 B | ~4,096 B | 0 B; identical recipe digest |

The tag contains exact compressed bit offsets. Whole ZIP reconstruction proves the same stream and verifies each indexed offset. Legacy requests still decode using the old format. Explicit Huffman header tables are separate from the index: they avoid decoding entire token blocks simply to discover coding trees. On the ZeroS3 source holdout the total added ZIP table bytes are 0.31% of input archive bytes, not a measured allocated-block or fleet-wide storage cost.

**Coalescing matters.** JSON 64 KiB explicit replay with the native window needed 624,830 plaintext bytes in 42 median calls. Fixed 256 KiB read-ahead used 711,776 B in three calls; offset-aware coalescing used the original 624,830 B in one call. It likewise changed 15→1 calls without adding median bytes on the source holdout. With 100 MiB/s and 5 ms per local simulated call, the four-range JSON median was ~185 ms legacy, 282 ms narrow-only, 63 ms fixed read-ahead, and 48 ms coalesced. These are shaped local timings, not remote S3 p95. The two extra read policies use the same tagged recipe.

**Independent stored-DEFLATE patch.** When every block stores literals, derive byte-aligned header and payload offsets from the already authenticated skeleton, binary-search only overlapping blocks, and keep all five exact header bytes. This also handles nonzero alignment padding and empty blocks. No format tag, producer change or index component is needed; full digest verification continues through the original path. Five local paired runs agreed on 2 MiB→4 KiB, one underlying call on both sides, and the same ZIP recipe digest. Scope is large all-stored DEFLATE members, not mixed compressed blocks.

**Negative and bounded results.** Direct range materialization sometimes reread overlapping 128 KiB predictor history, so a smaller unique span could require *more* logical reads than whole replay. A 16× or 64× sparser index greatly lowers bytes of metadata but can return substantial lead-in CPU and I/O. Seven token-count caps mostly switched abruptly between preserving predicted headers and making virtually all of them explicit on the major fixtures. Keep a simple exact policy rather than adding a global extra knob based on this corpus. Stored-only DEFLATE has no token-offset index at all; direct byte geometry is the appropriate separate path.

**Evidence.** Ten complete texts available in the cloud browser, plus a primary Recoil follow-up. 3,348 direct bit/byte comparisons over ten fixtures and three header modes, 472 native archive-range comparisons, 294 adaptive-header comparisons, and 648 stored-layout assertions in the edge lane. No byte mismatches. Both legacy and tagged layouts passed the ordinary B8 authority, ZIP and concurrency and DF30 cache suites. The dedicated tagged proof test rejects an offset that differs from the actual replay; the native, coalesced and stored target race tests passed.

Keep the [stored-DEFLATE patch](patches/native-zip-stored.patch) for source-forward adoption. The [tagged prototype](patches/native-zip-seek.patch) and [coalescing overlay](patches/native-zip-coalesce-overlay.patch) are research artifacts; the tag requires durable feature negotiation before use in any real store. [Sources](SOURCES.md) · [Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Next](NEXT.md)
