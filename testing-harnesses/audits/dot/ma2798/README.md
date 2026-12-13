# MA2798: exact-owner qualification of tiny-piece scheduling

Exact owner, byte-identical same-owner placebo and clean candidate
skipping speculative workers only for pieces ≤256 B. Tiny and wide
planted pack layouts plus normal versioned libarchive authority
history. Two cache budgets, three phases for planted cohorts;
six order-reversed triplets per lane. All 37,584 signed responses matched
the original release data.

- Tiny fixture CPU 0.536–0.577× with cache disabled and
  0.535–0.679× with default cache, all six paired wins in all six
  conditions. Wall medians 0.724–0.920×. Warm tiny allocation
  increased 2–3% in two phases.
- Actual versioned corpus showed no consistent gain over placebo;
  its observed tiny stored inputs are not all pin pieces scheduled
  by this path. Wide controls were mixed with no major timing gate
  failure; do not infer a standard CDC improvement.
- The candidate does not account for expensive tiny remote reads.
  Do not adopt it unchanged. MA2800 performs separate qualification
  of a conservative guard that leaves remote prefetch enabled.

The race checks covered 576 exact signed responses at eight clients
and the original repeated-span admission regression.

Standalone evidence only; no disk format or setting change on the
audit branch. Timings are local native measurements, not WAN tests.
