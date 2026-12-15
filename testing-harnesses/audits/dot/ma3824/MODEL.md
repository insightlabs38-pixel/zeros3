# Hosted sparse exception geometry

Across 65,536 abstract decode windows, set lookup, range-window
exclusion and an instruction-start-based ordered cursor agreed on all
12,765,053 valid positions, including 83,317 protected positions and
1,111,255 backward movements of the candidate slot. The first
possible future operand is bounded by the next instruction start,
not by the previous candidate slot. The false shortcut of advancing
the retained cursor by the operand therefore isn't used.
This is address-geometry validation, not executable replay,
allocation, throughput or instruction-frequency evidence.
