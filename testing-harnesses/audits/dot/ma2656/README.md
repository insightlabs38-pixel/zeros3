# MA2656: verify sizing on the real signed planning entry point

After MA2655's conservative bound, test skipping the
initial commit render only for validated, clearly under-cap
windows. The later encoder still checks the exact bytes
before dispatch. Over-limit or near-limit plans fall
through to the original render and error behavior. This
is independent of both roster sharing and keeping a
rendered buffer across transfer.

Compare duplicate stock controls to the gated size
check on 100 signed CMake/curl clone descriptions and
real target chunk negotiation, with exact planner outputs.
It does not dispatch benchmark writes or claim full
replication speed. Existing signed overlap and ordinary
window fallback tests are the separate regression controls.

All 30 signed planning arms were exact. Median CMake
allocation fell from 41.3 to 29.7 MB and elapsed planning
from 38.7–43.3 to 31.1 ms. Curl fell from 18.7 to 13.9 MB
and 15.9–16.4 to 14.2 ms. Both preconditions and plans
were unchanged. Three selected focused and three race
checks passed. The published patch has the probe switch
removed; MA2658 is the separate fixed-engine qualification.

This bound should be reviewed if commit JSON fields change.
It never replaces the final exact outgoing size check.
