# LR808 — Directory locality versus startup scan tax

[SplineFS (ACM ATC 2026)](https://telos.top/publications/) adapts
immutable subtrees to a shared learned directory index to relieve kernel
metadata residency. [HMFS (SoCC 2025), §§3–4](https://raw.githubusercontent.com/kurodes/SoCC25-HMFS/main/Accelerating_Distributed_Filesystem_Metadata_Service_via_Decoupling_Directory_Semantics_from_Metadata_Indexing.pdf)
separates point operations from ordered directory enumeration.
[The NSDI 2026 autonomous-driving storage study, §§2–3](https://www.usenix.org/system/files/nsdi26-xu.pdf)
shows why bursty point access and large directory enumeration can have
different scaling from steady metadata operations. These are arguments
to measure workloads separately, not to add a learned index to ZeroS3.

Price flat, 16-prefix, and 256-prefix directory routing on the cloud's
actual filesystem at 4,096 and 32,768 unique immutable files. Hardlink
identical small payloads into each lab layout. Record directory-only
allocated blocks, verify exact full enumerations and point reads, and
time warmed randomized open/read versus ordered full inventory.
No persistent-format recommendation without stronger deployment holdouts.
