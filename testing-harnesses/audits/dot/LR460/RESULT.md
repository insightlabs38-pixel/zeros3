# LR460: separate front-path latency, work admission, and durability

- [Ahn et al., FAST 2027 prepublication, §§4.2–4.3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-ahn.pdf):
  eBay's engine reduces background merge traffic, keeps stable read paths
  during temporary debt, and changes compaction aggressiveness with
  workload and disk pressure. The useful distinction for ZeroS3 is an
  optional performance schedule, not optional verification: leave the
  normal serial mode available and do not defer needed readback.
- [CakeMask, FAST 2027 prepublication, §3.3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yan.pdf):
  separates a volatile fast visibility structure from durable checkpoint
  state and gates promotion on the older of durability and reader
  frontiers. For future root metadata work, price a compact derived
  current view independently from archived versions and never let the
  volatile view become the authority. Do not copy row/MVCC format.
- [HATS, FAST 2026](https://www.usenix.org/conference/fast26/presentation/ren):
  joint scheduling is evidence for measuring interacting queues, not a
  license to infer foreground capacity from upload RTT.
- [Go container-aware parallelism](https://go.dev/blog/container-aware-gomaxprocs)
  and [runtime documentation](https://pkg.go.dev/runtime#GOMAXPROCS):
  scheduler width is not CPU quota. In particular, the default often
  does not fall below two even when an effective quota can. This
  explains why MA1282 is a worker-count experiment only.

[MA1283](../MA1283/RESULT.md) makes the interference visible even on an
unrelated store in the same process. Background finish time fell, while
foreground scheduled p95 rose in both workload lanes. Preserve both
measurements, and keep unprotected overlap out of the port recommendation.
