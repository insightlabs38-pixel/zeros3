# Qualify verified decoded scratch, separate from wire buffers
The laboratory pre-reserved a slice or grew before decoding. Prefer
an even narrower clean implementation: keep only the previously
successful DEFLATE result as scratch for the existing exact decoder.
No reservation based on the ahead-of-stream plan, no direct allocation
in the handler, no changes to length/full-digest validation or decoded
bounds, no changed raw ownership. In the all-growing worst case, the
existing decoder handles its own replacement. The receiver holds at
most one previously verified decoded allocation per admitted stream.
Existing serial CAS staging copies/writes bytes before each next body.

Require real cold flushes in two independent signed mixed raw/DEFLATE
batches with maximum decoded lengths, exact readback, and all existing
authenticated prefix/resume/refusal gates. The MA3456 allocation ratios
do not automatically apply to this narrower standalone version.
