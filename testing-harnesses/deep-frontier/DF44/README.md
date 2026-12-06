# DF44 · Compression architecture and computational frontier

**Verdict: (pending qualification).** One native mechanism is adopted. Small pack records (<= 4 KiB) are now
coded by a prepared-context DEFLATE encoder, replacing `compress/flate`. On a fresh holdout, maintenance CPU of
small-object stores falls to 0.34x (geomean) and their bytes by 1.35%, with no format change. Two frozen rules
fail as written. Both trace to one cell: H44-units cold allocation, +2.6%, inside the incumbent's own run-to-run spread.
Engine `zeros3.go` `37dd5920…`; DF43 `5f0c4694…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md)

## Where the cost was (Phase A, DF43 engine; `raw/dev`)
- Small-object maintenance (3,143 files): `encodePreset` 67% of CPU. Stdlib `fillWindow` alone takes 58%: Go 1.27
  re-encodes the 16 KiB DF35 context on every record's `Reset`. This is DF35's 1.6-3.1x maintenance cost.
- Cold rebalance: LZRC's optimal parse is 65-78% of CPU and dictionary trials 26% (g-net). LZRC already primes
  from a generation-stamped snapshot, so it has no re-priming waste (D44-I2/I3).
- Bytes after maintenance (small objects): payload ~57%, pack framing 22% (each record's digest stored twice),
  journal 9-19% (D44-I1/I4).

## Mechanism (DESIGN.md)
`pdContext` is an immutable hash-chain index of a pack's context, built once (`sync.Once`) and shared read-only by
all staging workers. `pdEncoder` is one per worker: context ‖ record window, lazy matching, and one final RFC 1951
block (dynamic, length-limited and complete, or fixed). It serves independent and preset records <= 4 KiB and
`packPriceLen`, so prices stay exact. The output is plain DEFLATE that the engine inflater and `compress/flate` both
decode. Codecs, fences, the DF35 admission rule and cold LZRC records are unchanged.
