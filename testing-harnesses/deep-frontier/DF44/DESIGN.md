# DF44 design: prepared-context DEFLATE for small pack records

## Problem (Phase A, DF43 engine 5f0c4694; `raw/dev/phaseA-maint-prof-g-small-df43.txt`)
DF35 primes each hot/warm small record (<= 4 KiB, codec 4) with a 16 KiB pack-local context. `compress/flate`
can only prime by `Reset`, and Go 1.27's `fillWindow` re-encodes the whole context every time. On a 3,143-file
store, `encodePreset` was 67% of maintenance CPU and `fillWindow` alone 58%. Every record is coded twice (the
independent incumbent, then the preset), and each staging window also rebuilt the writer (`NewWriterDict`).

## Mechanism (`zeros3.go`, section "Prepared-context DEFLATE (DF44)")
- `pdContext`: an immutable hash-chain index (4-byte hash, 2^15 heads, one link per byte) of the last 32 KiB of a
  context. `packDict.deflateContext()` builds it once under `sync.Once`; every staging worker of the pack shares
  it read-only. No mutable state crosses records.
- `pdEncoder`: per worker. Window = context ‖ record (contiguous copy). Record-local chains in a 2^12 table,
  cleared per record (16 KiB), then the context chain; chain depth 16, nice 128, one-step lazy matching,
  min match 4, every distance <= 32768. One final block: dynamic Huffman (length-limited by Kraft repair to a
  complete code) or fixed, whichever is shorter. Output stops at the caller's byte limit.
- Users: `encodeIndependentBelow` and `encodePreset` for records <= `packPresetMaxRecord`, and
  `packPriceLen` for the same sizes, so the planner's price stays the exact stored length. Larger records keep
  `compress/flate` (their per-record setup is amortized).
- Unchanged: codecs 4/5, `packlocaldict`, the DF35 admission rule (held-out pricing, two copies, 25% margin),
  the 1/16 record rule, cold LZRC records (DF23/DF33), readers. Output is plain RFC 1951; the engine inflater
  and `compress/flate` both decode it, so previous binaries read new packs (no fence is needed).

## Why not other forms
- Keep stdlib and cache writers per context: `Reset` still re-primes; the cost is per record, not per writer.
- Snapshot stdlib state: not possible through the public API; copying the package would duplicate a codec.
- Larger contexts: DF35 found 32 KiB = 16 KiB in bytes; with priming free the CPU argument is gone, but the byte
  argument holds (DEFLATE window 32 KiB minus the record).
