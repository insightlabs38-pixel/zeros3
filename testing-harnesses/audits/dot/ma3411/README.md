# MA3411: qualify standalone post-success busy checkpoint recheck

MA3388 and MA3406 show different worker interleavings can end
with unpaid debt. Recheck only after a successful generation
using the new published byte price and existing standby/close
rules. This standalone changes no multipart call sites; MA3392
remains separate. Use the controlled quiet case, existing
guard/size/concurrent cases, failed generation and close while
consolidating, plus process cuts. Keep the guard and static
producer check ordinary; race all runtime groups. Even if
qualified, extra checkpoint work is real and steady-write
foreground throughput is not established by this gate.

## Verified standalone DF104/105 patch
Six ordinary and five runtime race groups passed. The standby
recheck preserved exact independent full replay; existing
bounds, concurrent writers, failure, close-during-consolidation
and process-cut checks passed unchanged. Static producer identity
passed ordinary and exact stamp, as did both Linux builds and
zero-fuzz inverse. This is separate from MA3392 MPU-only.
The real-floor MA3406 lab documents the cost of an additional
generation; no sustained-throughput claim.
