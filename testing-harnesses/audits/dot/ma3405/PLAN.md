# MA3405: conditionally release complete durable followers

MA3399 verified that an earlier unit could already be durable and
signed-readable while its original follower waits for another slot.
Test a lab-only signal at the completed logical submission
boundary. The executing leader still serves its entire batch,
no durability or commit order moves, and a later panic may not
rewrite a result already read by a follower. Control ordinary
batch progress, later error/panic, untouched leader, and aggregated
submission boundaries. This is not a production default or a WAN
latency benchmark. Real high-contention qualification would still
be required if the behavioral trial succeeds.
