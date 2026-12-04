# MA32: representation policy, deferred work and read/closure planning

Pinned to DF37 tested d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356. DF38 at 1e9b70e1 remains active and centers on remote-managed retention/recovery, outside the normal-path optimization focus here. Start after repCandidate at line 62672, through openServedReader and before the DEFLATE layer. LR20 already tested stream buffer sizing; do not repeat that result.

Audit manifest-backed reads (including exact safe source routing), foreground idle/stop semantics, bounded deferred single-flight behavior, root publication and clone, liveness deduplication and virtual closure accounting, selected range paths and fallback. Find frequency and working-set cost first. A candidate may not relax per-object publication, required whole proof, range guards, exact byte reconstruction, pin/snapshot liveness, or shutdown decisions. Keep independent baselines and scope the strongest few experiments.
