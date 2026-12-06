# MA171: one source decode and bounded exact bundle inventory

Treat two candidates independently. Reuse the already materialized native
manifest, preserving existing failure order and full identity/schema/CDC
checks. For native source planning, fold exact digest/length pairs only
after a repeat-heavy prefix, with a hard per-operation cap and early
fallback. Preserve raw occurrence limits, output order and wire bytes.
Test phase allocations/time, low-sharing/high-cardinality controls,
migration representation, complete bundle verifier, exact old error
classes, and two-way distribution drift. Keep independently useful
patches, not a default based only on a synthetic inventory model.
