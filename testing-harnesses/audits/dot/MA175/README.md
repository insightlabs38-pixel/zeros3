# MA175: transparent metadata-only stream transport

**Retain an independent research prototype, not a different archive
format in the core CLI.** The wrapper compresses up to 32 KiB at a
time in the original descriptor/manifest prefix. It passes all
other bytes through. The receiver yields the exact native stream to
the original verifier/importer, including the original whole-bundle
digest. Codec workspace is request-local; no base dictionary.

| MA174 preview wrapped, P4 | Wire vs whole gzip | Encode vs gzip | Decode vs gzip |
|---|---:|---:|---:|
| cmark tree | 76,389 / 75,978 B | 0.54 / 1.83 ms | 0.38 / 0.51 ms |
| LZ4 tree | 146,596 / 146,136 B | 0.64 / 2.38 ms | 0.71 / 0.92 ms |
| jq tree | 167,435 / 166,115 B | 0.80 / 2.08 ms | 0.51 / 0.58 ms |
| Litestream tree | 1,494 / 1,271 B | 0.19 / 0.23 ms | 0.04 / 0.03 ms |

Six rotated repetitions. Tree comparators include all transport
framing. Reusing the flate reader does not alter size and cut some
decode allocation on multi-block prefixes; its timing is mixed.
Whole gzip stays simpler for general exchange and wins clear bytes
on the tiniest tree. This result is useful only where encoding
cost matters and both ends can opt into the transport.

Native v2 and v3 both verified and freshly imported all twelve
release/layout cases. The backpressured pipe produced the exact
original archive; a changed original footer was rejected by the
existing native verifier after wrapping/unwrapping. Bounded
malformed block cases, targeted race, standalone build and vet
passed. This wrapper never replaces native snapshot validation.
