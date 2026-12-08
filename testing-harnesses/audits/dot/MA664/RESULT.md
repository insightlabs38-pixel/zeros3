# MA664: fault qualification of the per-file receipt experiment
**Scoped race gate passed; hold production.** Both controlled low-space outcomes used the existing half-cache reclaim rule: when the second spare probe recovered, the extra page wrote exactly; when it remained low, the extra page was skipped. In both cases the retained page stayed exact and measured ext4 allocation equaled the settled charge.

A real prefix write followed by a deliberately reported ENOSPC produced no cache hit, retained an accurate block charge, and left the existing page intact. An independently injected descriptor-stat failure used the conservative reservation; an ordinary repeat write reconciled it to actual ext4 blocks and returned the exact page. Each case passed twice under the race detector, along with the MA663 tail test. This is not a real full-device, crash/reboot, or filesystem-portability test, and does not qualify a hard physical bound during delayed filesystem allocation. The generator's I/O hooks are experimental.

Apply the generator to the private MA663 source, gofmt, and install the accompanying test alongside the pinned DF55 source tests. See its runner and raw filesystem receipt.
