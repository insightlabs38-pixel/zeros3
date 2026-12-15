# MA4018: frame construction dominates the tensor planner profile

Two exact four-version dry runs offered 19 options (5 ZN7)
and planned 2,845,201 bytes, allocating 1.020 and 1.022 GB
inside the optimization. Two NoZN7 controls offered 14 and
planned 3,520,411 bytes with 760–762 MB allocated. These are
different candidate sets and sizes; the control isolates one
dependency, not an alternative claimed faster at equal storage.

Sampling after setup subtraction identified:
- xdEncodeFramed flat: 244–246 MB (about 535–546 MB inclusive).
- xdResidProgram flat: 170–197 MB, part of that inclusive total.
- xdDemote flat: 57–69 MB; indexed base matching also prominent.
- NoZN7 still showed around 538 MB inclusive at xdEncodeFramed;
  optimize storage-frame construction before replacing the
  exponent encoder or re-running isolated entropy prices.

CPU also spends time in SHA-256, matching and memory moves.
These profiles do not justify skipping verification or matches.
MA4054 isolates output pre-sizing and lazy construction of
residual operations, with the native wire and planner kept exact.
