# MA2472: standalone per-worker SHA-256 sum scratch

Prove only the scratch allocation portion of MA2468 on exact DF87 16a1be9 preview, with no freelist, different hash state lifetime, or alternative proof scheduling. Decode and compare the sum immediately using a worker-local reusable array; no slice escapes into a result or another worker. Run native report/proof equivalence and the targeted race pair. Full settled allocation/timing remains in MA2468; the strong result was the isolated per-manifest allocation avoided.

## Result
The clean candidate b99649fc3a2764e9fdaa4fa4c8bcb8fddbf410d4 reapplied byte-for-byte. Five native focused tests and two targeted races passed with no benchmark hooks. The allocation finding is per manifest and no full-store speedup is inferred. The larger freelist remains experimental.
