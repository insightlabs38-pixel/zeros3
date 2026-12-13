# Independent group-rewrite memory patch

Port only MA2745's sparse victim buffer reuse and keep the single
victim path unchanged. Remove all diagnostic flags and pre-copy
heap instrumentation. Capture exactly the tested deciding frames
before each reuse; preserve the scan, mutation/lock ordering, tomb
and legacy proof, append and unlink behavior. Require exact
report/group digests on both retention lanes, native B9 actual
object lifecycle, fault and concurrency race checks, exact owner
reapplication, producer stamp, and both Linux builds. Do not
combine with the separate append reuse patch in this artifact.
