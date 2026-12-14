# MA3118 · Cross-field parity gate for the archived point reader

The clean point projection skips unrelated materialization but still
validates every encoded field. Compare against the unchanged full
decoder across raw/canonical manifest IDs, ETags, shared or distinct
version IDs, UTC/offset timestamps, different sequence ordering
and exact absent replies. This is an internal codec test using
generated valid rows and harmless truncation controls, not network
testing or a new engine change.
