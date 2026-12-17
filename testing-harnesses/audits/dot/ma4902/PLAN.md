# MA4902: compute the native commit window byte budget without a full copy

The planner marshals a complete commit envelope just to compare its byte
length against maxNativeBatchBytes. The actual sender marshals it again
after negotiation and possible transfer. Keep the original cap and
actual sender unchanged. In the experiment, size only the planner's
validated canonical chunk references while using Go's exact JSON
encoder on the metadata/precondition headers. Do not retain a second
serialized payload across the lookahead wait. Nil/empty arrays,
escaping, condition fields, wrong-width fallback, and both sides of the
existing size limit must match the exact typed envelope.

Independent real signed source/destination pairs with changed metadata
but already-present payload, so planning exercises the nonempty commit
envelope without confounding upload. Compare duplicate controls;
separate measured allocation and time from all pure sizing controls.
