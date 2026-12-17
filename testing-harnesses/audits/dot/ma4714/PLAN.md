# MA4714: profile fresh signed fork before selecting another optimization

Use only the exact DF121/122 baseline. Profile 48 authenticated fresh
128-key batches and exclude corpus creation and signed post-checks
from the CPU profile. Difference heap samples from immediately before
and after the measured phase. Require exact request counts and signed
body checks. Distinguish whole-phase cost from package-level counts;
make no patch or CPU regression claim from this profile alone.
