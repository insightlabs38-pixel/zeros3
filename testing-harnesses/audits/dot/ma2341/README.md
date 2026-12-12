# MA2341: reuse the native block count already read for dictionary citations

The first pass of `buildRemoteReadIndex` reads each native block header to find referenced dictionaries. Retain its count in a lazily allocated ordinal vector, skip the second header-only read, and still check the count, codec/record bounds and length when reading the full table. Preserve the full pack hash and raw block hashing. Compare full reuse atop in-place output against in-place output alone and two incumbent labels.

On the two native release-derived packs, 73 and 78 header reads per builder call were removed, reducing ReaderAt calls by 28.5% and 25.7%. Bytes read fell only ~0.1–0.2% because those are 36-byte reads. Combined allocation count fell ~31% relative to stock (direct output alone ~16%); CPU was mixed. Two generated raw controls were unchanged in read count/allocated bytes. All 1,792 builds emitted identical read-index bytes at both alignments; no offload/upload latency claim.

Reproduce with `bash ma2341/run.sh` and the pinned MA2328 inputs. `python3 ma2341/analyze.py ma2341/raw/native.log` enforces the one-read-per-table difference; restore raw from the gzip/base64 part list and verify its SHA. MA2342 compares this simpler candidate with a fully preplanned output arena.
