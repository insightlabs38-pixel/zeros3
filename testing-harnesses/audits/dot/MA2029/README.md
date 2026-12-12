# MA2029: explicit unrolling and dense index loop controls
DF80/DF81 stock. Follow-up to MA2025 now includes actual zero-bit
sampling (as well as 2/3-bit layouts). Exact index slots, anchor/drop
counts and matcher ops for all 36 native cases.

Dense specialization mode 1 skips the sampling check only at zero
bits. It helped curl (~0.75× median) but not nginx (~1.02×) or zstd
(~1.13×), with wide timing spread. Unrolling four streams (mode 2)
also failed to win (1.04–1.12× on zero-bit family medians).
Neither qualifies production. Time is paired index build wall using
recycled tables, not end-to-end optimizer CPU.

Generate the test variants from pinned source and use LR651 archive
helpers and inputs. Run TestMA2029DenseAndUnrolledIndexExact.
