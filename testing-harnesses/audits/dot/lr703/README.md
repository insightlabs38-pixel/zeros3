# LR703: Separate quieter maintenance from lower write amplification
[MINOS, FAST '27 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf)
measures invalidation time in subsequent logical write volume and clusters
more virtual classes into a fixed physical stream budget. Its objective is
additional spare space from mixing mismatched lifetimes; its theoretical
oracle assumes unavailable future information. ZeroS3's same chunk can
remain reachable through different object versions, snapshots and records.
One overwrite is not necessarily physical invalidation. [LR685](../lr685/README.md)
already charged partly filled streams and [LR686/687](../lr686/README.md)
priced bounded single-stream reshuffling; neither justifies a repeat as an
ordinary-size default.

[Physical Garbage Collection, FAST '17](https://www.usenix.org/conference/fast17/technical-sessions/presentation/douglis)
separates container-oriented physical scans from namespace-oriented logical
marking. The analogous opportunity in DF82's quiet passes is reducing the
cost of enumerating the same files after the authoritative mark, not
changing use of that mark. [XLL, NSDI '26](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
reuses a payload between two persistent layers. [LR674](../lr674/README.md)
already tested journal predecessor reuse; it does not justify omitting
a required proof or making the directory inventory authoritative.

Do the narrower experiment first: [Go's WalkDir](https://go.dev/src/path/filepath/path.go)
uses lexical depth-first traversal, does not follow directory symlinks, and
constructs full child paths. MA2273 defers leaf path construction until
needed; MA2274 tests sorting only directories plus potentially eligible
leaves. Keep exact output order at the same deletion budget and the same
metadata age/existence checks. Both benches enumerate only. A lower listing
cost is not a lower device WAF, bytes reclaimed, or changed keeper set.
