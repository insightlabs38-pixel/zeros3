# MA4734 complete: verified grouped reads cut calls, not ordinary time

On real ext4 hot raw packs, stock and grouped paths verified every
record header and digest, plus the same whole SHA and MD5. Exact
normal and race held. The stock path already used the same serving
FD and worker scratch holder, so this does not count that as a gain.

Per four complete reads, ordinary medians:

| Fixture | Calls, stock→grouped | Verified bytes | Wall, A / grouped / A2 | Allocation, A / grouped / A2 |
| --- | --- | ---: | --- | --- |
| Medium | 192→28 | 12,585,984 | 32.94 / 32.90 / 32.96 ms | 1.81 / 2.10 / 1.81 MB |
| Wide | 1,476→216 | 100,686,912 | 268.80 / 285.80 / 263.00 ms | 3.95 / 8.55 / 3.95 MB |
| Small | 4→4 | 16,448 | 47 / 49 / 59 µs | 19.6 / 19.6 / 19.6 KB |

Race also cut wide calls and roughly doubled its allocation, with
mixed timing versus ordinary. This is verified API-call accounting
in a quiescent fixture, not a device I/O claim. Do not promote this
variant. [MA4736](../ma4736/PLAN.md) isolates span allocation and
the second traversal before considering any other change.
