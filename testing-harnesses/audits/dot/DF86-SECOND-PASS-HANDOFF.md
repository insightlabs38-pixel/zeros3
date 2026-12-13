# DF86 batch transport: second-pass choices

Audit base: exact intermediate integration b51a46e774bd71e13486f32218390466a57d5fce.
Do not apply to a different engine without checking all affected source regions.
Earlier consolidated Verify, sync metadata and snapshot candidate:
[MA2510](ma2510/README.md), separately sealed and cross-built.

## Best independent candidates

- [MA2515](ma2515/README.md): keep exact immutable transfer membership and
  allocate filtered copies only if adjacent windows intersect. Three focused
  and two race groups, with precise disjoint/sparse/full/warm signed windows.
  No wire changes. MA2513 is the isolated allocation evidence.
- [MA2516](ma2516/README.md): directory destination ETag projection. The actual
  native signed response shrank from 26,206 to 989 bytes on two release objects
  plus an empty object and error controls. No source or retained descriptor
  changes. The [legacy-binary receipt](ma2518/README.md) confirms old-peer fallback.
- [MA2519](ma2519/README.md): encoding method for full descriptions. It preserves
  the JSON bytes and avoids reprocessing the typed response envelope. The native
  [signed and budget checks](ma2521/README.md) are independent from destination projection.

## Do not select on current evidence

- [MA2511](ma2511/README.md): bounded reuse of a preflight control saves about
  12% wall time in the 384-key lane, but keeps an extra 303 KB per prepared
  window. Not a default without a two-window heap holdout.
- [MA2512](ma2512/README.md): source-owner index saved only a few percent vs
  the faster control. [MA2517](ma2517/README.md) and [MA2520](ma2520/README.md)
  found no uniform capacity policy for fused directory scans.
- [LR743](lr743/README.md): keep native window allowance; current 512-file
  comparison tolerates per-call delay much better than 32, while clear
  advantage vs 128 disappears without added delay. Unchanged default cap.
- [LR745](lr745/README.md) and [LR746](lr746/README.md): keep default locality.
  Its whole-pack deletion beat the alternative digest layout plus hypothetical
  discard on the measured curl release histories. Current snapshot reachability
  correctly pinned every old record despite pruning ordinary history.

[MA2522](ma2522/README.md) extends optional projection to namespace
destination comparison; it still compares complete identity and metadata
when IfUnchanged is enabled. Exact native 37,599→2,873 bytes for the
richer response, with two equivalent skips and metadata-only changes
correctly retained. This is independent of the unchanged-wire choices.

The reordered work is available without a protocol change: [MA2524](ma2524/README.md)
qualified the clean combined code, and [MA2527](ma2527/README.md) sealed it as
a byte-for-byte add-on over MA2510. Apply those two sealed artifacts in that
order. The wire projection is separate. [MA2526](ma2526/README.md) explains
why destination projection helps shared and asymmetric links but does not
remove the full-source critical path on equal independent links.

[MA2525](ma2525/README.md) preserves a stateless, independently qualified
registry optimization. [MA2532](ma2532/README.md) did not justify a
persistent reverse index for the ordinary tested occupancy. For a
bandwidth-constrained source reply, [MA2536](ma2536/README.md) is an
independent explicit gzip prototype over MA2527; no installed client is
changed. The local throughput cost still argues against a default
([MA2534](ma2534/README.md)).

[MA2541](ma2541/README.md) binds the preview tests to the official
DF86/87 close: all 354 root Go/module inputs and the precise engine
are unchanged. [MA2538](ma2538/README.md) qualifies the typed describe
dispatch independently over MA2527, with exact signed bodies and much
less allocation. These add-ons remain separate from research/next.

The final unchanged-wire dispatch/roster/digest composition is
[MA2549](ma2549/README.md), a sealed add-on over MA2527 with native
interaction checks and both Linux builds. It does not include projections,
gzip, or the separate Verify-memory research.
