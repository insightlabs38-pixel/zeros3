# MA3154 — preserve original errors in the protected-history prune fast path

Standalone exact DF95/96 owner experiment, gated on MA3142 natural release
evidence. Only count entirely protected, validated persisted histories;
no changes to selection and no journal writes. A valid all-protected
row contributes its original examined and matched counts without producing
removal IDs or allocating a decoded version array. All other rows use
the existing planner. If the no-materialization walker fails, use the
existing full decoder, retaining its exact error class and namespace
health behavior. Leave the single-key and overlay semantics unchanged.

Compare against extracted, unmodified owner functions in the same build:
wide and sparse exact plans, a stable precedence control for age and
keep-last, byte/order parity, normal and race, naturally encoded curl
history, and existing tests. Known-error behavior is a production gate,
not inferred from valid output. No lease, format, native body proof,
retention deadline or policy change.
