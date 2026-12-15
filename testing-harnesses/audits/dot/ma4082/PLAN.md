# MA4082: exact CLR signature slot allocation passes

Two independent Roslyn profile samples attribute 16.4–16.9 MB to growing
short-lived signature slot slices; IL token slots (9–11 MB) have longer
lifetimes and remain out of this sweep. Reuse a small bounded scratch
only when each immediate consumer discards its slot view before parsing
another signature; no cross-object scratch sharing. In the sizing
passes, count validated slots without keeping individual positions.
Keep the same kind dispatch, strict validation, byte advances and
per-signature/aggregate caps, signature identity, and emitted references.
Compare scratch and count independently and combined, exact authentic
Roslyn components/output/proven work, native managed lifecycle, ordinary
and race. Allocation evidence, not a default or speed promise.
