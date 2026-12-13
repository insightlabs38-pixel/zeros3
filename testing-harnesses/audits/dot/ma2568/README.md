# MA2568: separate cumulative Verify allocation savings from process peak

MA2566 compared total allocations inside repeated Verify calls.
Check Linux process high-water RSS now, using one process per
run, the same executable, the same real 120k-object native
fixture and two duplicate stock controls. Report both default
study and tighter 192 MiB Go soft-limit conditions at the
same two maintenance workers. Preserve exact report digests.

Peak includes store open, runtime and report generation; it
does not measure only Verify and the Go soft limit is not a
process RSS bound. Look for separation across repeat runs
rather than converting the 37 MB cumulative saving into a
claim about resident memory.

All 24 independent process executions returned the same report SHA.
At the 3,000 MiB soft cap, stock median process peaks were 184.5
and 185.8 MiB; candidate was 164.6 MiB. Every candidate run was
below every stock run there. With 192 MiB set, stock medians were
178.3 and 186.2 MiB; candidate was 161.1 MiB, with some individual
overlap against the lower stock arm. For the same 120,000 roots
cumulative Verify allocation also fell by roughly 36.5 MB inside
these standalone processes. None of this is a hard memory cap or
a claim about wide shared-history/authority workloads.
