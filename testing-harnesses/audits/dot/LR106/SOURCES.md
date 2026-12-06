# Primary research

- [Moving on From Group Commit: Autonomous Commit Enables High Throughput and Low Latency on NVMe SSDs (SIGMOD 2025), full author PDF](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/latency.pdf).
  Their separation of queue delay, flush and acknowledgement informs
  the two distinct counters. ZeroS3's centralized store is not their
  decentralized logging architecture.
- [Wang et al., NVLog (FAST 2025), full paper](https://www.usenix.org/system/files/fast25-wang.pdf).
  Its backend write aggregation is distinct from using an existing single
  authenticated J2 group; we do not substitute asynchronous durability.
- [Shawger et al., XLL (NSDI 2026), full paper](https://www.usenix.org/system/files/nsdi26-shawger.pdf).
  Separating duplicate bytes from durable transitions motivates a paired
  compact-codec control that keeps flush count the same.
