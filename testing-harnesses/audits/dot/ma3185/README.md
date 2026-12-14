# MA3185 · Avoid unused portable framing on signed snapshot opens

All 16 fresh processes used the 29,126-path CMake snapshot fixture and
returned 7,168 exact signed replies. The recreated portable frame
SHA agreed with the hash-only helper in every process. Each measured
open phase created four signed sessions after a disposable warm open.

| Paired control | Open allocation ratio | Open CPU ratio | Open wall ratio |
|---|---:|---:|---:|
| Hash only / stock | 0.832× | 0.979× | 1.016× |
| Hash + prealloc / prealloc | 0.755× | 0.763× | 0.790× |
| Prealloc / stock | 0.975× | 1.138× | 1.203× |
| Both / hash only | 1.059× | 0.976× | 0.942× |

Hash only used less allocation in three of four stock pairs and
all four comparisons holding preallocation fixed. Live session heap
was effectively unchanged, and the isolated hash CPU/wall controls
do not establish a speedup. Preallocation did not earn inclusion.
[MA3187](../ma3187/PLAN.md) ports only the exact portable identity check
for non-portable readers; full-frame exports stay separate.
