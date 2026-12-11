# MA1209: isolate read-into reuse from network and filesystem moves

Use native cache files with controlled holes, 12.5% and 100% hit
fractions and a non-existent file control. Alternate seven pairs over
an unchanged read sequence and check output, miss/hit transitions,
retained successes and short tails. Report paired CPU and cumulative
allocation. Avoid unsupported sparse file assumptions: each miss still
executes the full existing proof path and related read.
