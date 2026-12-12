# MA2052: bounded output for losing DEFLATE candidates

Pinned baseline: ZeroS3 `4074ce8cc838b1dfee37962979978d1adcefa1ea`, Go 1.27 linux/amd64.
Same three public archive families and policies as MA2051, using the LR651 Go helpers and LR631
corpus. Apply the generator to a pristine copy, then run TestMA2052BoundLosingDeflatePayload and
TestMA2052StrictCodecOutputLimit. Compare cap modes 0 (stock), 1 (normal), 2 (dictionary), 3 (both).
Every one of the 108 configurations preserved exact envelope, base references, and requested layout.
The unit test covers cap exhaustion, equality, and compressor reuse.

Both caps had median wall ratio 0.993 frame-only, 0.924 planner, 0.977 without demotion; median allocation
ratios 0.954, 0.994, 0.970. Dictionary alone had no consistent benefit. The whole planner does substantial
work before the bounded writer sees output; nine cases with process-wide allocator counts do not establish
an independent end-to-end win. Keep this as a reproducible experiment, not a product patch.
