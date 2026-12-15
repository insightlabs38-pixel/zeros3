# MA3508: XML and wide-lock changes compose in the signed mix
Ten fixed normal cohorts per mode and size, including both stock
controls. Each used 16 signed LIST,128 HEAD and 16 durable PUTs;
all XML and written values matched. Reduced race cohorts also
matched. Rows below are ordinary process-wide medians, not peak.

At 4,096 buckets the combined median was 26.25 MB cumulative
(55.90/55.75 MB stock), 35.66 ms total (55.46/51.61 ms stock).
Lower than both stocks in 10/10 allocation and 9/10 total time.
HEAD p95 5.02 vs 9.82/7.75 ms and PUT 4.70 vs 11.44/7.87 ms,
each favorable 8/10. XML alone took 37.44 ms, HEAD 6.37 and
PUT 8.41 ms; the wide unlock helped point/write fairness beyond
the XML-only case. At 2,048, combined HEAD/PUT beat both stocks
9/10 each and cohort wall 10/10. At 64 the lock guard is off;
combined vs XML-only timings are repeats of the same code.

Do not add the isolated MA3498 and MA3500 percentages. Advance
only their precise composition to the clean MA3512 gate.
