# MA397: Measure actual optimizer cache envelopes in raw packs

Use two native optimizer graph fixtures (DF24's mixed store and twelve additional edited families). Mirror the complete ZPC1 files into one native raw pack per entry kind. Verify native pack records, exact source ZPC1 bytes, embedded key, CRC and complete DEFLATE payload. This does not write an index into the live cache, change admission, or remove any original cache entry.

| Fixture | Envelopes | Loose allocated | Packed allocated | Warm verify median loose / packed |
|---|---:|---:|---:|---:|
| DF24 mixed | 38 | 356,352 B | 249,856 B | 0.58 / 0.59 ms |
| Expanded | 206 | 1,466,368 B | 770,048 B | 3.10 / 3.01 ms |

Actual st_blocks includes native pack data/index/footer; does not include a new application key-to-record locator, inode/directory footprint or opening index caches. The byte reduction is from avoiding small-file rounding, not changing compression. Small counts and warm timing do not establish read performance. Pack-granularity invalidation and selective cache eviction are unmeasured, including new kind-specific producer identities. Do not substitute pack-based storage for per-entry cache budget without separately proving ranked admission and pricing compaction.

Run with MA382's exact zeros3.go and migrated root test suite: go test -v -run '^TestMA397NativeCachePacking$'. No engine patch selected.
