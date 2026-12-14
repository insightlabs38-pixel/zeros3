# MA3185 · Paged snapshot open should not build unused portable frames

Use MA2503's previously qualified canonical digest idea on a different
current hot path: the signed restore session open and full non-portable
descriptor reads. Today these build the full legacy frame and promptly
discard it. Keep exact canonical JSON, frame header length and CRC32C,
then verify the same SHA-256 without making the framed copy. Portable
exports must still return exactly their original bytes.

Separately cap a decoder's first valid-row allocation at 4,096 entries
to avoid repeated slice growth without trusting an arbitrary declared
row count to reserve large memory. Use an exact independent four-arm
CMake fixture (stock/hash only/preallocation only/both), known authentic
path names with a bounded pool of stored manifests, and legacy error
and frame checks via the ordinary session suite. Measure cumulative
allocation and CPU for four signed opens, not just the helpers.
Keep effects separate, test exact readback and do not change formats.
