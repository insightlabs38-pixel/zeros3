# MA2918 · Hold stat-wrapper change after mixed concurrent serving

35,840 timed, exact in-process signed ranges. The scoped
SyscallConn.Control method kept the same file-stat counts and
lifetime/size checks as stock. On small-heavy traffic, paired
median batch wall was 6.6% lower with one client and 3.9% lower
with eight; the peer p95 was 10.7% and 24.2% lower. Timing wins
were not universal. Balanced traffic reversed the peer result:
p95 7.7% higher with one client, 8.1% higher with eight, and no
robust aggregate wall advantage. Allocations fell under 1%.

The small isolated win from MA2914 does not justify changing
the refresh wrapper for all workloads. No default patch.
Preserve the held-out signed experiment via `bash ma2918/run.sh`.
