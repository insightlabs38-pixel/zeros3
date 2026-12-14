# MA3100 · One scan for choosing transaction groups

The exact owner algorithm and both alternatives matched all 20,000
cut controls, including disabled and non-transaction lanes. The
per-record candidate used 0.43–0.67× median kernel time for sparse,
mixed, dense and tight cases, versus 0.94–0.97× in the corresponding
identical-path controls. However, zero-record metadata took 1.43×;
the per-request candidate also regressed the large single submission.
Hold both variants. The next design should preserve the zero-record
prefix path. These are isolated kernel timings, not lock-wait or
durable throughput.
