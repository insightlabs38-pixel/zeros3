# MA3257: Separate CLOCK and adaptive feedback from background hit reporting

MA3255 on the unedited DF96 owner proved that a real background
hit, while not admitting, can change the next serving victim.
4,096 background hits also loosened the adaptive throttle without
one admission. Test a two-factor design: stock, separate
feedback, neutral recency, and both. Preserve aggregate reported
hits/misses (required by DF96), expiry and verification, all
foreground reads, and both CDC/authority mode propagation.
Check all four combinations on exact signed bodies and retain
the original DF96 reference tests. This is an isolation witness,
not proof of a universal latency or cache-hit improvement.
Later interference and shared working-set traces must price the
chance neutral background hits hurt legitimate optimizer reuse.
