# MA4358: one digest-owner table instead of per-object credit maps
Native commit statistics credit the first successfully committed
object for each missing digest, including that object's repeated
occurrences but not later objects' repeats. One validated ordinal
can encode the same distinction with no per-object credit map.
Wider entries may offset that on distinct-heavy workloads. Test
4,096 exact outcome sequences including failed acknowledgments,
allocation and CPU across three duplicate shapes, signed real
native replication and all bytes/statistics. No plan, wire, input
authorization or destination state change.
