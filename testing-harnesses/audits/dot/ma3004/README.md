# MA3004 · Combined DF92/93 portfolio with exact direct counts

Use [sealed-df9293-portfolio-with-direct-counts.patch](sealed-df9293-portfolio-with-direct-counts.patch)
at DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`,
engine `bcdd973656f44d850732d9949b40186f7c7b0b07`. It
replaces MA2989 and MA2998 rather than stacking stamped patches.
Existing owner changes, verification and producer closure stay
intact. Physical read reordering, weighted counts, compact
inventory, discovery experiments and catalog changes are excluded.

MA2996's dense queries used 45–47% less allocation and 51–55%
less CPU; sparse timing was near controls. MA3001's archive
mixed-load test met both CPU and foreground GET p95 gates
on all 3,000 exact signed responses. These are workload
results rather than a universal serving-speed claim.

All 16 focused and 16 race groups passed, including signed96
for abrupt regroup and 36 independent signed archive queries
plus 36 exact ranges per phase. Exact reapply and Linux amd64
and arm64 builds passed. No full root-suite rerun.
