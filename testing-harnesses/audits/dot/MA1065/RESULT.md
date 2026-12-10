# MA1065: qualified byte-aligned FPE packing

Clean independent patch against integrated DF65/66 097a411. FP32 sign+mantissa occupies three little-endian bytes and BF16 one byte. Use those directly without changing exponent stream, rANS setup, wire bytes, or unaligned F16 behavior.

- Original/new encoded packets and decoded words matched across width and length edges plus a pinned real checkpoint F16 control. Four focused and two race-enabled cases passed including archive model history and exact feature/retention tests.
- Standalone Linux amd64/arm64 builds passed. MA1062 isolated timings favored the aligned lanes; this is not an overall model-store speed claim. Does not enable symbol-vector omission.
