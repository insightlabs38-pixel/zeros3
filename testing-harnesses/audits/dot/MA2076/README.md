# MA2076: join the frame heap estimate to actual local admissions
MA2074's allocator ledger included frames that might instead go into
the separately copied shared compiled cache. Track the actual decoded
operations that enter a request-local body during 54 signed release
whole/range responses. All reads exact; all 56 local admissions had
matching decode receipts.

Existing cumulative book charge 498,388 B versus 832,204 B of
operation and aliased program backing capacities. Highest measured
body charge 75,517 B versus a peak 132,832 B estimated backing.
These are slice backing capacities, not process RSS or heap-class
accounting, and this fixture did not approach the 8 MiB soft cap.
MA2077 tests the soft budget on a deliberately pressured framed object.
