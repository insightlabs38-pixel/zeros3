# MA3081 · Multi-object DELETE queue and roster allocations

Each submitted group stays whole across the transaction-group cut.
Only the first member's completion signal is read, but DF94 allocates
and closes one channel per key. Test one signal per submission, separately
from a contiguous stable request roster sized to eligible keys instead
of allocating one request object per key. Keep member order, early
per-key errors, every result, and publication semantics unchanged.

Measure native signed DELETE with 1/32/256/1000-key missing-member,
quiet, duplicate and mixed unsupported-version shapes. Include actual
existing keys, checked version history and exactly matching response
XML on overflow/error controls. Do not infer end-to-end durable writes
from the missing-member fixture. Hold selection for mixed concurrency,
panic/fault and race validation of any clean queue patch.
