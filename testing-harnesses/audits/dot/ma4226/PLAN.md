# MA4226: factor cross-subread decoded window reuse

MA4212 observed adjacent decoder calls within one archive range or
whole-object response. At 512 KiB, requests are split into two calls;
at whole object size, the 4 MiB internal buffering also produces
two decodes. A window spanning a boundary can be rebuilt twice.

Compare existing per-call 16 MiB cache, a matched fresh 1 MiB cache,
and a 1 MiB window-only cache retained for adjacent calls on the same
body. Factor the 16K narrower-window fresh/retained pairs as an
additional control. Keep fresh resolver/base/gap/aux session state,
drop retained windows on errors/nonadjacent reads, and do not permit
cross-object or cross-request retention. The public codec read still
creates a fresh session. Check exact signed/archived results, raw
base read bytes, small/full/unaligned controls, and retained-cache
high water. No elapsed claims from the instrumented run. New default
would require an independent clean patch and real client pressure.
