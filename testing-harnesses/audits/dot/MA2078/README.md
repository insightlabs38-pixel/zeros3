# MA2078: charge what decoded frame arrays actually retain
Pinned baseline `4074ce8cc838b1dfee37962979978d1adcefa1ea`; engine
`868278220390caececb35454554b72693d5e4101`. Standalone patch. Charge
the capacity of decoded operations and, only when a literal or residual
aliases it, the program's backing array. A primed LZRC frame's retained
window also includes its prefix. Store the charge per local frame and
subtract that same charge on eviction.

The 8 MiB limit remains soft: preserve the native FIFO, its minimum
sixteen frames and explicit fixed-frame cap. Shared compiled program
cache semantics, formats, and exact reads are unchanged. The measured
quantity is reachable backing capacity, not whole-process RSS.

Actual local insertion at the controlled 512-frame pressure point
held 8,370,560 B with the corrected charge, versus 24,628,540 B at
only 4,316,921 charged bytes in the old policy model. It evicted 338
frames; an evicted frame decoded back to exact bytes. Direct LZRC
coverage checks prefix charging only when an operation aliases the
window. Normal signed canaries stayed byte-exact. Re-decode cost under
large repeated sweeps is a tradeoff; this is budget accounting, not
a service speedup.

Qualification: 144 exact envelope/layout cases, 54 signed whole/range
responses, native pressure and LZRC slice tests. Four focused tests,
three race tests, both Linux builds and portable fresh patch staging
passed. O/P definition stamps were refreshed and re-key those plan
caches; no content-record or persisted codec compatibility change.
