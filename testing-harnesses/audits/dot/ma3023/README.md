# MA3023 · Direct frame-size selection helps pure catalogs, hurts mixed

Sizing fresh scratch from each memo's validated frame length
saved ~197 KB in short legacy and ~180 KB in paged scans,
all six pairs. Wide legacy CPU stayed near parity, unlike
MA3008's uniform shrink. Every SHA, byte bound and recovery
check is unchanged.

Mixed small-first needed a small then large allocation: peak
cumulative allocation rose 22%. Large-first allocated about
the same but CPU was 1.124× versus A/A 1.074×. Do not make
per-descriptor sizing default. All 90 scans and 10 signed
queries, page damage and same-ID replacement were exact.
A once-per-scan size choice is a better next test.
