# MA2882 — Direct compact decode removes transient allocation penalty

At 1,114,112 naturally persisted rows, direct construction from
the checksum-verified bucket bytes kept the same 19% resident
metadata reduction as post-decode compaction. It reduced full
reopen allocation 3.8% versus flat, where post-decode compaction
increased allocation 1.6%. No wide table is allocated when the
direct bounded representation fits; wide fallback remains exact.

CPU and wall during reopen were mixed; signed serve wall medians
were 1.076× after-compaction and 1.087× direct versus flat. All
1,008 signed ranges, deep verification and pack bytes matched.
Do not make it a default serve optimization. Retain the memory
candidate pending a real read-latency justification.
