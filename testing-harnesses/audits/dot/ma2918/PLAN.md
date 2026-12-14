# MA2918 · Mixed and concurrent signed checks for lifetime-safe fstat

MA2914 found a fast one-piece path but mixed wider-object timings.
Retest stock versus the public SyscallConn.Control-based approach
only, not unwrapped Fd. Force fresh one-piece, wide and no-authority
sources with independent seeds, mix small-heavy and balanced
traces, and check 1 and 8 concurrent clients on fixed ext4 fixture
conditions. Record distinct peer p95 as well as batch timing, exact
read bytes, active stat count, and allocations. Hold if the one-piece
gain merely moves cost to wider reads or peer tails at the observed
scale. The change never skips stat, invalidation, or lifetime locks.
