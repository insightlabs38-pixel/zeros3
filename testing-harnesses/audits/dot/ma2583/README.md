# MA2583: test end-to-end signed sync with compact holders

Compare duplicate stock and MA2582 in one test executable, with
stock and candidate both using the same MA2581 descriptor fix.
Fresh destinations receive 32/256/992 actual CMake file members.
Use native signed describe/negotiate/upload/commit, verify every
object byte, and keep reports, bulk request counts, commit counts
and wire bytes identical. The test switches only the holder
representation. Report allocation/time variance and small-case
overhead; the algorithmic probe reduction alone is not an upload
speedup claim.

All 27 native signed arms matched complete stats, object bytes,
bulk/commit request counts and wire bytes. At 992 files, stock
time medians were 112.1/95.3 ms, candidate 100.5 ms. Candidate
cumulative allocation was 32.82 MB versus 32.38/32.40 MB.
At 256 files the candidate was 31.6 ms versus 28.6/29.2 ms;
the 32-file medians stayed within control variation. Each arm
used just one bulk request and one commit (992-file uploads:
3,766,982 wire bytes). This pure holder index is not a
qualified blanket default for the measured signed workload.
Keep the exact patch for larger or more contentious mixes.
