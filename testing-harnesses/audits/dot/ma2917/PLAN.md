# MA2917 · Applied native full reopen with bounded seal scratch

MA2913 cut grouped replay allocation using raw CRC bytes and
value-only rows, without a second parsing pass. Test the combined
arm against the exact MA2909 qualified bundle, now with real
namespace/object reopen and signed routes. Use two truly written
24,000-pin ext4 stores, ordinary 1 MiB groups and small-group
64 KiB sensitivity (not proposed as a default). Compare seven
interleaved opens per lane, then exact deciding and older state
and 336 signed reads in each. The original size cohorts and
complete physical grouped bytes must match across arms.

Test-only switch; no format, validation, disk or tail-read
changes. This measures warm full reopen, not cold media latency.
If it holds, qualify the shared parser without alternate versions.
