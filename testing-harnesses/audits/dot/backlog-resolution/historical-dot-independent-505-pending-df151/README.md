# 505: F22-I015 native seal logical I/O and process physical accounting

Test-only DF151 instrumented copy, no production patch. F22 observed extra process read_bytes during text churn/sealing, not reproduced in random control. This experiment uses actual ordinary valid local writes of 256 real text-churn or deterministic random 16 KiB objects with 64 keys, warm and separately advisory eviction requested on the fixture's own segment files. Segment body proof, exact native layout scan and fixed regions get file-specific logical read accounting; /proc/self/io records separate process aggregate physical/logical deltas for writes and seal. A successful advisory hint does not prove cold pages; process read_bytes is not per-file physical attribution. All normal reads, deep verification, reopen compare the original bytes. No changes to production verification, durability, or active source; no privileged filesystem operations or external systems. Actual qualification pending.


Exact original historical artifact sha256: 26ac00d3ff1bccc919f4db5170a1c8282de8102374e2f89d91b5e096d0d4c6b2. Independent study or checkpoint; not a cumulative patch.
