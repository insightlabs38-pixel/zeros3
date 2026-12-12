# MA2252: Qualify the 4 MiB bounded singleton proof workload separately
Apply with zero fuzz to DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`,
engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`. Patched engine
`f7377e000a85b000b5bab1bb9af6735b83678b71`. This is a separate stand-alone
variant of MA2240. Relative to MA2240 it changes only the singleton guard
from 2 MiB to 4 MiB. It does not include the raw direct-view change in MA2250.
Do not stack the patches.

Use the same memory an ordinary single PUT already needs. The pack proof
is scoped inside the PUT, independent remote readback remains mandatory,
the 256 KiB prepared-index retention bound remains, and group policy is unchanged.
Inputs prove one real small group in nginx, four newly eligible zstd
singletons, and three newly eligible curl singletons alongside one larger pack
that stays on the ordinary path. Current and historical bodies and native
artifacts are verified through close and reopen.

MA2241 measured reduced logical local reads and unchanged origin bytes.
MA2247 confirmed the full upload buffer was not left live in its measured
checkpoints. These results do not establish a production peak-memory or latency
bound; MA2256 separately tests the cutoff under a constrained Go runtime.
