# MA2859 — Identity read workers improve fresh wall time, with a warm trade-off

Compared the same 4,096 native V2 file identities and sizes, charging
result allocations, work dispatch, join, and serial cache updates.
All observations were exact. Four workers on the fresh-identity
lane used 0.494× wall and 0.813× CPU, both seven of seven paired wins,
at 1.034× allocated bytes. Two workers used 0.531× wall.
With prevalidated identities, four workers used 0.641× wall but
1.109× CPU and 1.098× allocation. No worker default selected.
[MA2865](../ma2865/PLAN.md) charges complete reopen versus the fenced
baseline. Fresh identity here means uncached engine metadata, not
cold disk; filesystem cache was warm.
