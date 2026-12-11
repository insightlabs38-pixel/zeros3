# MA1156: isolate DF70 prefetch accounting drift

MA1153's typed metadata port returned the same bytes and piece work, but the existing DF70 test detected two extra store-chunk-cache misses under prefetch. Compare that one unmodified control 16 times on the byte-identified closed DF69/70 engine and on the unqualified MA1153 trial. Isolate it from any earlier tests or patch families. Preserve all passing and failing receipts. A difference in counters is not evidence of a data change; do not weaken a gate or blame the port before comparing against the baseline.
