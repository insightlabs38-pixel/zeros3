# MA787: SST payload-only LZ4 read patch — qualified

Standalone on closed DF63 `ed7845dbe22cbea82ff60203d6208f77333a4e24`. The existing SST read-only block decoder no longer retains sequence descriptions it immediately discards. The shared parse still counts every sequence and applies the same limits and checks; analysis/recipe APIs still obtain the same descriptions. No buffer reuse, persistent format, codec enabling, recipe-selection or external dependency change.

The [native screen](SCREEN.md) covered two pinned RocksDB tables, 600 rows each: CPU 0.436/0.417 and allocated bytes 0.244/0.224, with improvements in all nine interleaved trials. Exact rows and LZ4 recipes matched. The Zstd control was neutral in allocated bytes, timing variable. Scope: actual table opens and verified key/value block scans, not service request throughput.

Four focused Go 1.27 Linux amd64 race tests passed: pinned native scan and recipe parity, native SST representation range reads, pinned hard LZ4 producer output and producer identity. Canonical producer regeneration changed only the source stamp; per-kind sums remained unchanged. Zero-fuzz patch reapplication reproduced source SHA-256 `b6db90abdb23b9f63023334162b7410377ee981554356d8755e2e4585148d22d`. No full suite, service throughput or production merge.
