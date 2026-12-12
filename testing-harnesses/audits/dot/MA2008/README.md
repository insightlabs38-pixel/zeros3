# MA2008: validation-only table parse did not earn a production split

The builder previously builds per-block slices even though it
uses only the validation error. This prototype skips those
slices while performing all the original size, layout and
record checks. Header reuse stays enabled in both arms.
All six MA2006 source/codec index outputs matched the stock
bytes, and file calls and delivered bytes stayed identical.

Cumulative allocations fell only 0.6–5.7% and CPU was mixed
(including a slowdown on the native SSA sample). That is not
enough to introduce a second usage mode for the shared parser.
Keep the qualified MA2007 header reuse independently.

Reproduce on DF79 with the MA2002, MA2005 and MA2008 generators,
the MA2005 and MA2008 Go tests, and the same pinned archive
inputs and ext4 workspace as MA2006.
