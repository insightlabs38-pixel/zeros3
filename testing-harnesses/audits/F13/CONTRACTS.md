# F13 A: contracts of ZeroS3 and the closest alternatives

Every parameter below was read from a pinned source in this session (path:line
given) unless marked "doc" (vendor documentation page, fetched) or "not
examined". Versions follow the campaign's earlier pins (C1 install.sh, C19
tools.sha256) where they exist. Cells without a path or "doc" (for example restic's in-memory index, Borg's
chunk cache, MinIO erasure coding) restate the systems' documented designs and
were not re-read here. Nothing here is a benchmark: it says what each
system promises and at which granularity, so that a comparison can hold the
contract equal. Raw extraction notes: STATE.md and the working notes.

## Contract matrix

| System, version, path | Unit of reuse | Authority and identity | Integrity at read | Access geometry (smallest verified read) | Retention and reclamation | Memory/index and network shape |
| --- | --- | --- | --- | --- | --- | --- |
| ZeroS3 e8e86c5, zeros3.go | Gear CDC 16/64/256 KiB (182-191, findCDCBoundary 615), SHA-256 chunk ids; plus format-aware exact reconstruction (gzip, deltas, residual copies) | S3 namespace and history roots own manifests; content-addressed chunks in packs; one writer process | Per-record SHA-256; codec-6 LZRC records carry a 36 B block table entry (stored length + plaintext SHA-256) per block (9168-9174) | Hot: record or 64 KiB LZRC block (nativeBlockLog 16, 11794; max 128 KiB, packBlockMaxLog 17). Remote cold: 16 KiB GET/cache pages (remotePageBytes, 36911), raw records verified per 16 KiB page from the local read index (38440-38800) | GC by reachability from roots, recompress and compaction under an optimize budget (DF24-DF27) | Local locator (DF21); remote packs with a local stub; requests are ranged GETs of page runs |
| restic 0.20.0 (internal/repository, restic/chunker v0.4.0) | Rabin CDC, min 512 KiB, max 8 MiB, ~1 MiB average (chunker.go:17,19, 20-bit split mask) | Repository of encrypted blobs addressed by SHA-256 of plaintext; snapshots are trees | Every blob encrypted and authenticated; pack header authenticated | Whole blob (0.5-8 MiB) | prune --max-unused default 5% (cmd/restic/cmd_prune.go:81); packs 4/16/128 MiB min/default/max (repository.go:27-29) | Index of all blobs loaded at start; local backend precreates 256 pack subdirectories (internal/backend/layout/layout_default.go:75) |
| Borg 1.4.5 (src/borg/constants.py) | Buzhash CDC, 512 KiB min, 8 MiB max, ~2 MiB average (lines 73-76) | Repository of id-keyed chunks (keyed hash with repokey modes); archives are item streams | Authenticated encryption per chunk in encrypted modes | Whole chunk | Append-only segments up to 500 MiB (line 34); compact reclaims | Chunk index cached locally |
| Kopia 0.23.1 | Buzhash "DYNAMIC-4M-BUZHASH" (repo/splitter/splitter.go:89; min avg/2, max 2x avg) | Content-addressed BLAKE2B-256-128 (repo/hashing/hashing.go:51) | AES256-GCM-HMAC-SHA256 (repo/encryption/encryption.go:55); Reed-Solomon ECC available but off by default (cli/command_repository_create.go:49) | Whole content (2-8 MiB typical) | Packs up to 20 MiB by default (repo/format/format_provider.go:103); full maintenance rewrites | Index blobs, local caches |
| casync/desync v1.1.5 | Buzhash CDC 16:64:256 KiB (cmd/desync/chunk.go:36) | Index file (.caibx) lists chunk ids; chunk store addressed by SHA-512/256 (digest.go:11) | Per chunk hash after decompression; compressed chunk files ".cacnk" (converter.go:107) | One chunk (16-256 KiB), one GET per chunk from an HTTP/S3 store | No repository GC beyond pruning unreferenced chunks | No packing: request count grows with chunk count |
| Hugging Face Xet (doc: huggingface.co/docs/xet chunking.md, xet_dedup.md) | Gearhash CDC, target 64 KiB, min 8 KiB, max 128 KiB | Chunks hashed with a BLAKE3-based MerkleHash; xorbs aggregate up to 64 MB / 8,192 chunks; shards list xorbs | Hash-verified chunks | Chunk ranges inside xorbs | Server-side; global dedup queried about every ~4 MB of data via an HMAC-protected API | Client caches shard metadata |
| eStargz v0.16.3 (containerd/stargz-snapshotter estargz/types.go) | Per-file gzip members, optional chunking inside files | OCI layer digest; TOC "stargz.index.json" with per-entry ChunkOffset/ChunkSize/ChunkDigest | Per-chunk digest in the TOC | One gzip member (file or chunk); prefetch landmark orders hot files first | Registry semantics | Footer 51 B locates the TOC; lazy pull by HTTP range |
| SOCI v0.16.1 (awslabs/soci-snapshotter) | Unmodified gzip layers; external index ("zTOC") | Index artifact references the layer digest | Layer digest; span checksums in the zTOC | Span of ~4 MiB of compressed input (soci/soci_index.go:81, defaultSpanSize) decoded from a gzip checkpoint holding a 32 KiB window (ztoc/compression/gzip_zinfo.h:62) | Layers below 10 MiB are not indexed (defaultMinLayerSize) | Index lives beside the image; random access needs window + span |
| zstd seekable format (zstd 1.5.x contrib/seekable_format spec, from the cppzst@2.0.12 tarball) | Independent zstd frames chosen by the writer | None (format only) | Optional per-frame XXH64 checksum in the seek table (Checksum_Flag) | One frame; seek table in a trailing skippable frame (magic 0x8F92EAB1) | None | Frame size trades ratio for access |
| MinIO module v0.0.0-20250907161309-07c3a429bfed | Whole object (no dedup) | S3 namespace, erasure-coded object parts | Bitrot hashes per shard | Object range | Lifecycle rules | Compression off by default (internal/config/compress/compress.go:55-57); when enabled only listed extensions/MIME types (lines 48-49) and objects of at least 4096 B (cmd/object-handlers.go:88), with S2 |
| Git LFS cleaning, SeaweedFS, Garage, RustFS | not examined in F13 (no new source pinned beyond C1/C19 binaries) | | | | | |

## What is genuinely different

1. Granularity. ZeroS3, desync and Xet reuse at 16-256 KiB; restic, Borg and
   Kopia at 0.5-8 MiB. The large-chunk tools trade dedup of small edits for
   fewer index entries and requests. A fixture of 1-16 MiB (C1/C19) falls
   below or near their chunk size, so those runs measure whole-file
   compression plus repository overhead, not their dedup (F13-003).
2. Verified small reads. Only ZeroS3 (64-128 KiB LZRC blocks, 16 KiB raw
   pages), desync (one chunk) and the zstd seekable format verify reads
   smaller than ~1 MiB without decoding a large span. SOCI's 4 MiB span plus
   32 KiB window and eStargz's per-file members are coarser. ZeroS3's cost is
   page rounding and whole-block decode (P1, P2): a 4 KiB cold read moves
   28.9 KB of pages for 11.8 KB of compressed bytes needed.
3. Format-aware exact reconstruction (gzip archives, structured deltas) has
   no counterpart in the examined systems; it is where C19's large gains
   came from (TypeScript 4.79 MB vs CDC 8.26 MB). Xet uploaded 4.19 MB for
   the same second TypeScript archive (C19 README), which fits gzip
   defeating byte-level CDC, not a weaker chunker.
4. Durability contracts differ. restic, Borg and Kopia encrypt and
   authenticate every blob and assume an untrusted backend; MinIO erasure
   codes across drives; ZeroS3 single-node relies on hashes and its own
   journal. Any storage comparison must state this (C19 does, in one line).

## Codec standing at equal access geometry (reused receipts, not re-run)

F13 did not re-run general-purpose codecs: F9 already measured them at the
same 64 KiB restartable-block geometry with matched denominators
(audits/F9/README.md, raw/codec_ref.jsonl; 11 objects, 84.34 MB). The engine's LZRC stores 40.15 MB where
LZMA-6 stores 39.66 MB (+1.2%), zlib-6 45.75 MB and Go DEFLATE-6 47.84 MB; on
the seven DF23-overlap objects LZRC 30.58 MB, LZMA-6 30.16, Brotli-11 30.28,
zstd-19 32.64. Whole objects: LZRC 37.49 MB vs LZMA2-9e 36.54. So at equal
geometry LZRC is within about 1-2% of the best general-purpose codecs and
ahead of zstd; its remaining handicap is block restarts (F9-008), which is
what P1 attacks. zstd and Brotli were not re-run on new objects because
installing them was left to the owner (F9's note), and F13 kept that.

## Equal-contract comparison rules used in F13

- Report marginal bytes over each system's empty repository, measured the
  same way (sum of st_blocks over the store tree, as C1/C19 do).
- Hold compression comparable: MinIO with MINIO_COMPRESSION_ENABLE and empty
  extension and MIME lists (compress everything) next to its default.
- Fixtures at least 8x the largest default average chunk size (16 MiB for
  restic, 32 MiB for Borg) or, where the tool allows it, equal chunk
  parameters (Borg --chunker-params, Kopia splitter choice).
- Separate request count, transferred bytes and stored bytes; price them
  only through stated parameters (raw/p2/PRICES.md).
