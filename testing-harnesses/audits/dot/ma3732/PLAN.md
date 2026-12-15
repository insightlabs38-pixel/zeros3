# MA3732: isolate engine descriptors before drawing device conclusions

MA3716's adopted namespace checkpoint stayed fully resident; MA3730's
exact standalone copy evicts on readonly, writable, raw and second-process
passes, but not while a touched map is resident. Check the engine's own
matching file maps and wait for owned namespace background work. Compare
warm, same-FD hint, independent PID/FD hint, separately reopened FD,
and direct buffered-file probe on the same cloned inode.

Observe page residency immediately before the real exact plan and verify
device and checked page counters separately. Label a cold run only when
the residency and device accounting show it. Tests explain measurement
behavior; do not remove verification or alter default I/O.
