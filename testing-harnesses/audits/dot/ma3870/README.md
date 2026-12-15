# MA3870: victim-selection headroom on actual pack geometry

Actual ZeroS3 put, compact, retire and prune produce nine pack
candidates in each of two native cases. The existing byte-budget
selection and a bounded exhaustive shadow table consumed the
same observed pack metadata. All 44 recorded capacity rows match
normal vs race. Fully dead packs stay outside the rewrite budget.
After a stock apply, surviving bytes and deep-verified reopen agree.

A source-only shadow improves estimated reclaim in 13 of 44 rows,
but only three improve when stage cost cannot increase. Best bounded
witness: 80 KiB source budget, stock 33,040 B expected reclaim at
41,600 B stage estimate, reference 41,300 B at 33,232 B staged.
This is a 25% estimated opportunity there, not an actual filesystem
reclaim result. Most budgets have no such opportunity. MA3890 tests
a narrowly bounded exchange with actual stock-vs-patched maintenance,
before any integration choice. No alternate selector was installed
in this batch.
