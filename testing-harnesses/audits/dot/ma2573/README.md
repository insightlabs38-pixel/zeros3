# MA2573: screen bounded, work-owned COVER scratch reuse

The small-record preset builder allocates two 2 MiB tables per
pack context even when one maintenance operation builds many in
sequence. Extract the exact 16 KiB-context trainer from the pinned
engine. Compare duplicate stock with work-owned table reuse and
table-plus-joined-buffer reuse over changing real release samples.
Byte-compare every selected dictionary, including after a larger
prior call into a smaller sample. No global pool, concurrent
sharing, new hash or altered training policy. Report retained
scratch separately from total allocation and require native
maintenance/peak evidence before recommending it.

All 24 arms selected byte-identical contexts. Across 12 calls,
table-and-joined reuse reduced median cumulative allocation
from 52.54 to 5.40 MB on CMake and 53.44 to 6.55 MB on curl.
Median native method times moved about 31–33→23 ms and 43–44→31
ms. The retained workspace was about 4.48/4.76 MB respectively;
table-only retained exactly 4 MiB and cost modestly more churn.
This is not full maintenance timing or measured peak. Prefer a
bounded single maintenance owner's transient scratch (no global
pool), require actual packed outputs and a concurrent pressure
control before selecting it.
