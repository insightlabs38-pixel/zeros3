# MA1185: grouped binary offload observations avoid unused hex buffers

**Decision: qualify the narrow grouped observer after MA1184, not every
reachability call site.** The old and new paths produced identical root
event order, current/history/snapshot/multipart scopes, chunk digest
lists and logical lengths. The 1,024-object fixture explicitly included
shared alias roots, an overwritten version, snapshot and multipart
fallback. Exact dry plans, three applied loopback offload checks, 18
signed remote ranges and deep Verify passed.

| Small objects | Paired allocation ratio vs MA1184 path | Paired CPU median |
|---|---:|---:|
| 16 | 0.826× | 1.004× |
| 512 | 0.939× | 0.968× |
| 1,024 plus shared roots | 0.888× | 0.920× |

All allocation pairs improved. CPU ranged across parity in all cohorts;
no speed claim or public networking. This work preserves the old
hex-ref fallback for multipart and transformed roots, and only borrows
the already validated binary roster for manifest-root observations.
