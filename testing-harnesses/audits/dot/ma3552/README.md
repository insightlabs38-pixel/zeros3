# MA3552: clean bounded oldest-first expiry alternative
Only the real 128-upload automatic expiry call ranks ages, and
only when the entire active registry contains at most 4,096
sessions. Keep immutable capture under Store.mu and sort outside.
The one-row maintenance idle probe retains the existing early
stop; clear discarded pointers and cap the selected slice so
unused part graphs do not remain referenced during aborts.
No persistence, expiry cap, grouped abort or interactive API change.

Four ordinary and three runtime race groups, Linux amd64 and
arm64 builds and exact forward/inverse. The one-row probe
allocation gate, exact tail clearing, real capped oldest aborts
and signed remaining roster across durable reopen passed, as
did v1/J2 existing UTC scope and rollback controls.

MA3550 measures real duplicate-burst physical reclaim and lock
cost on release data. Do not infer age priority helps all
workloads. MA3554 tests its interaction with grouped expiry.
