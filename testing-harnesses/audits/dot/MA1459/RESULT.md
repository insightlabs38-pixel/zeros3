# MA1459: allocate exact ZMF4 write capacity

Calculate the serialized field widths from the same parsed UUID, ETag, content-type, timestamp and digest decisions that drive encoding. Reuse the parsed first digest when checking an object's optional identical SHA. All 108 candidate comparisons maintained byte-identical output; each candidate's requested capacity matched its output length exactly.

| Manifest | Old requested capacity | Exact | Old → exact allocated bytes |
|---|---:|---:|---:|
| Typical one chunk | 270 | 85 | 288→96 |
| Distinct object digest | 270 | 117 | 288→128 |
| Multipart ETag form | 249 | 95 | 256→96 |
| 64 metadata fields | 4,578 | 3,241 | 4,864→3,456 |
| 1,024 chunk references | 37,098 | 36,946 | 40,960→40,960 |

The single-allocation count and storage bytes do not change. Encoder median timing was usually lower in the combined arm but small cases were noisy, so treat this as a write-allocation improvement pending real PUT measurements.
