# MA4524: parse overhead is small in bytes and unresolved in timing
Disable only sparse-offset construction on the same candidate checker. In 64-parse rotated batches, a real 8,192-member-shaped flat recipe allocates about 2,485,576 B per parse without the index and 2,487,624 B with it (2,048 B extra); the 1,024-member case adds 256 B. Below the activation cutoff 128 is unchanged.

Parse-dominated timing overlaps. At 8,192 members and no seeks, medians were 1.33 and 1.30 ms; at 32 seeks total per parse they were 1.43 and 1.43 ms. Small-width timings varied substantially amid GC. These do not demonstrate a cold latency gain, and no favorable p95 is claimed. The verified native same-wire behavior and isolated eligibility kernel are separate from actual signed request timings.
