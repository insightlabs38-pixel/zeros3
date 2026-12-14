# MA3086 · Real bulk DELETE timing: allocation yes, speed unproven

All 120 signed 128-key batches used fresh live roots, returned the
same response bytes, advanced exactly 128 journal sequences, and
retained checked history after reopen. The two durability modes were
tested separately. Setup PUTs and validation were outside timing.

Signal-only removed 126–128 allocations and about 1.5–1.7% of allocated
bytes on paired medians. Wall-time ratios were 0.997 and 0.999 for the
split and publication-unit modes. CPU was noisy: split paired CPU
was 1.44×, with unchanged A/A also at 1.22×; the publication-unit
arm was 0.92× with A/A 0.94×. The combined roster arm removed roughly
5% of allocation events; latency gains did not separate reliably
from unchanged controls across both modes.

Keep MA3084 as a qualified standalone allocation change, not a claim
of stronger bulk DELETE throughput. MA3090 instead tests the larger
queued request value itself.
