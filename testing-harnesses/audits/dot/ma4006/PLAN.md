# MA4006: write the first managed spool run from its staged bytes

Read-only DF110/111. Stock writes the first memory-resident
payload to a temporary data file, then reads it back per row
while separately writing the ordered run. The first run can
write the same sorted rows directly from the already owned byte
array; later runs, accounting, bounds and encoded order stay
unchanged. Compare exact run bytes, final stable digest, EOF,
temp cleanup, process counters and elapsed separately. Include
no-spill, all-zero, small/dense and wide/duplicate-key inputs,
existing managed lifecycle, ordinary and race. First-arm effect
is bounded by the staging threshold; do not claim block I/O
from /proc byte counters or imply every later run avoids a copy.
