# LR120: lease only the buffers the native ingest can use
Test eager capacity against taking a shared free buffer first and adding new ones only under pressure. Compare fixed 3/4-cap controls with a six-cap lazy policy, exact data/checksums, slow sinks, fragmented input, and concurrently interrupted pipelines. Measure ownership, not inferred RSS. Keep normal publication and authority untouched.
