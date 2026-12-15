# MA3463: clean aggregate-sized signed bulk scratch
Keep the qualified MA3431 binary descriptor behavior and size
two bulk scratch buffers from the smaller of the legal maximum
and the already validated aggregate. The cumulative-length
check still occurs before slicing. Gate exact signed small and
near-limit bodies, dishonest-response refusal, malformed/over-budget
frames, partial repair/retry, race, both Linux builds and inverse.
Alternative to MA3431, not additive. Native-stream sizing is separate.
