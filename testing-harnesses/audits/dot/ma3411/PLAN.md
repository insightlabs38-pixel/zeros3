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
