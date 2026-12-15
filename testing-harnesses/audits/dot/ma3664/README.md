# MA3664: reuse an already checked long literal boundary

The per-body cursor saves a header parse and the otherwise
redundant re-access to its verified piece. Five interleaved
rounds, 128 internal 4 KiB reads per trace, passed byte-for-byte
over native stored pieces. Two ordinary and two race groups
also exercised mixed copy/literal, nested, malformed and
corrupt-piece tests in all three candidate variants.

| Warm trace | Stock medians | Literal cursor | Cursor + piece ordinal |
|---|---:|---:|---:|
| Sequential | 72–86 µs | 55 µs (4/5 wins) | 56 µs (5/5) |
| Far-local | 43–45 µs | 32 µs (5/5) | 32 µs (4/5) |
| Reverse | 93–143 µs | 98 µs (2/5) | 70 µs (4/5) |

Timing covers only internal reads, not signed end-to-end
requests. Per-arm allocations and charged piece bytes matched;
no cold, whole-request or remote traffic improvement claimed.
The single-read control was inconclusive. Carry only the
narrow literal cursor to MA3680's clean signed gate. The piece
ordinal arm alone did not demonstrate a broad benefit.
