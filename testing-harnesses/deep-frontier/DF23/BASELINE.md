# DF23 baseline map (research/next at ce32a45, before any DF23 change)

## Record codecs (section 4b)

| Codec | Meaning | Written by default? |
| --- | --- | --- |
| 0 raw | payload = logical bytes | PUT ingest (segments, direct packs), incompressible records |
| 1 deflate | one raw-DEFLATE stream, level 6 (`flate.DefaultCompression`), kept only if it saves ≥ 1/16 | `compact`/`repack`/maintenance with `-compression auto` |
| 2 blocked | B5 restartable record: block_log, 36 B/block table (len + SHA-256), blocks of raw DEFLATE primed with an optional pack dictionary | only with `-record-blocks N` (labelled research) |
| 3 dict | pack-local 32 KiB dictionary record for codec 2 | with codec 2 |
| 4 / 5 preset | ≤ 4 KiB records primed with a pack-local preset context | opt-in `-prefix` |

`packPriceLen` prices exactly `encodeIndependent` (DEFLATE-6 + 1/16 rule); it does not price
codec 2 or presets. The codec-length rule (`checkPackLengths`) forbids a blocked record that
is not smaller than its logical bytes, so incompressible data can never be restartable.

## Cold reads (section 13g, 14)

* Offload keeps index + footer in a sparse `ZSRB` stub; the body `[16, indexOff)` is read
  through the page cache (16 KiB pages) with validated ranged GETs.
* `manifestReader.span` → `casReadSpan` → `readPackedSpan` serves a partial chunk from the
  covered blocks only for **codec 2 and a hot-tier primary**. A cold or remote copy, and any
  raw or codec-1 record, is read and SHA-256-verified whole.
* DF22's measured workload was PUT-ingested (raw records), so 4 KiB remote reads fetched
  whole 16–256 KiB chunks: 45× overfetch.
* `readPackedSpan` trusts the block table it reads from the pack body and verifies each block
  against it. For a local pack that is the local-disk trust domain; for a remote body a
  forged table plus forged block would pass. **Partial remote reads of codec 2 would be
  unauthenticated if the hot-tier condition were simply removed.**
* `packWindows` rounds partial reads to 128 KiB windows read through `openPack`; on a remote
  body that is a 128 KiB GET.

## Tier lifecycle

* `tier rebalance` moves/rewrites packs (rewrite uses `Compress` = DEFLATE codec 1), never
  offloads; `remote offload` is a separate exclusive command.
* Remote page cache is memory only (64 MiB); read-ahead is a fixed 4 MiB window.

## Existing native entropy code

Section 16i/16d hold exact zstd/Brotli/LZ4 *replay* decoders (FSE, Huffman) for
representation authority. They reconstruct third-party streams; none is a pack codec.

## Highest-value missing work

1. Authenticated partial reads for remote bodies, for raw as well as blocked records
   (fixes DF22's 45× without requiring recompression).
2. A pack codec materially stronger than DEFLATE-6 at 16–64 KiB independent blocks, decodable
   per block, written by ordinary maintenance for cold data.
3. Rebalance-integrated offload; bandwidth-aware read-ahead; a disk cache only if measured.
