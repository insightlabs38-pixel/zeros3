# MA3273: Empty-session filtering still helps after compact marks

The incumbent in this differential is **already** the qualified
[compact multipart run](../ma3268/README.md). The candidate filters
session entries with no live parts from standalone reachability capture
only. These numbers are incremental; do not stack with MA3262 savings.

Median allocated bytes for 65,536 added sessions:
 
| Populated fraction | Stock A / filter / stock A |
| --- | ---: |
| None | 15.29 MB / 72.25 KB / 15.29 MB |
| One in seven | 17.38 MB / 4.57 MB / 17.38 MB |
| All | 29.97 MB / 32.21 MB / 29.96 MB |

At high density the candidate grew its pointer slice and spent 7.5%
more allocation; the ~74 ms candidate median was slower than either
stock median (~66 and 64 ms). All-empty medians were ~2.90 versus
~27 ms. Timing controls at smaller scales can be noisy. The fixtures
use a real verified part and an independent actual expiry/reopen
workflow, not a full writer-contention replay.

Normal and race both matched exact mark tables, 66 visible LIST
and Stats sessions, first-part transition, and physical cleanup with
live bytes preserved. Keep this variant non-default. [MA3278](../ma3278/PLAN.md)
tests detached part arenas to try to remove dense clone work without
adding a persistent hint, changing the epoch path, or holding the
Store mutex while sorting or validating.
