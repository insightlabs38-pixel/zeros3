# MA4232: attribute the allocations that single-parse Parquet still pays

MA4216's ordinary wide-file controls halve parser allocation calls,
but the direct adapter still allocates about 28–32 thousand objects
per parse. Profile the immutable stamped production candidate after
its full qualification. Keep the actual two pinned shapes and
exact signed checks. Capture allocation objects and bytes for the
direct parsed path and the serialized incumbent control separately;
report call-path shares, not total latency from a rate-one profiler.

Use Go's allocation profiler locally; publish a function-level summary
and reproducible script, not machine-local raw profile paths. Do not
try a second allocator rewrite until the profile attributes what
dominates and what input bounds the proposed reserve would need.
