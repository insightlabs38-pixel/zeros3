# MA3319: Signed source classification, with explicit legacy fallback

A mixed 21-object signed replication test used real authority
and ordinary 2 MiB objects. The experiment first requests
a classification-only response from supporting sources; the
ordinary full descriptor is still used where replication needs
it. The four cases keep exact transfer statistics, destination
body bytes and published versions.

| Source case | Full reply bytes | Class reply bytes | Total describe bytes |
|---|---:|---:|---:|
| Stock | 50,573 | 0 | 50,573 |
| New capability and valid echo | 20,831 | 3,154 | 23,985 |
| Prior peer, no capability | 50,573 | 0 | 50,573 |
| Capability advertised, echo absent | 50,573 | 3,154 | 53,727 |

A working capability saved 52.6% of measured describe bytes;
the old peer saw no projection and an absent echo caused one
real full fallback. Both ordinary and race matched all four measured
counts. This is not total replication traffic or an end-to-end
latency result. The version/name/protocol
checks and partition failure controls are retained. Hold a
default protocol change until broader paired holdouts.

[Fixture correction](FIXTURE.md) · [Normal](raw/focus.log) · [Race](raw/race.log)
