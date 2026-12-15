# MA3367: age-only protection without constructing typed history

MA3362 can count a fully protected row only when KeepLast
proves protection from the count. A separate sufficient case
is that **none** of the archived timestamps comes strictly
before the cutoff, even if keep-last is absent. Determine
whether a fully checked age-only proof could reduce allocation
on real young namespaces.

Do not assume archive sequence implies increasing wall time.
Match both UTC/legacy time representations, exact cutoff ties,
clock reversal, expired rows at the start/middle/end, and
invalid payload handling. The old decoder remains responsible
for exact error reporting and any row that might select data.
An early expired row can bail out cheaply; a late expired
row can otherwise force near-double traversal. Price both
against the real published namespace with identical plans.
Only progress if the warm all-retained win survives mixed
age populations without slowing the usual pruning path.
