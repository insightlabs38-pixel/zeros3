# MA1218: compact rows and fuller charging have distinct cache effects

3072 exact signed replies from three native offloaded stores, two
alternation shapes, 64/128/512 KiB configured limits and four paired
repeats. Median origin wire bytes were unchanged in all four crossed
comparisons; two pairs differed by one 65,536-byte decrease. Only
variable wire and array storage is counted below, not Go maps or RSS.

The 64 KiB raw/DEFLATE pair is the deciding control: wire-only stock
charged 60,424 bytes, but retained 66,984 and loaded indexes four
times. Counting the same wide arrays dropped one resident and caused
31 loads. Compact rows plus the fuller charge kept both under 61,752
bytes and restored four loads, still with exact signed responses.
Changing just policy/accounting is not free.

The 64 KiB three-store mix loaded 32 indexes in every arm. At 128
and 512 KiB, compact rows kept the same hit/miss counts; the resident
wire+array model was lower (e.g. 123,247 → 115,687 at 128 KiB mixed).
End-to-end wall and CPU varied, so do not transfer MA1212's isolated
lookup speed to signed latency. Qualify compact rows independently;
keep more complete charging separate and do not change the cap or
the existing single-large-entry exception from these traces.
