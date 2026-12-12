# MA2213: Combined remote index, prefetch and disk-write scratch qualification

Apply `df81-remote-read-and-scratch.patch` to pinned DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`; engine blob `c1195c1794e81ca57cf1c046c3c4ef5ee8623166`. Combines the three standalone patches MA2193 (compact read-index view), MA2198 (skip discarded fully covered span planning), and MA2209 (four-idle-buffer cap for synchronous persistent page writes). One generated source-fingerprint change; producer digests, all bytes on disk and wire, and existing admission/eviction rules unchanged.

Tested zero-fuzz application, 11 focused tests, 10 focused race tests, and 248 measured signed responses per focused/race run across the three fixtures. Cache images stayed identical within the repeated scratch fixture. Both Linux amd64 and arm64 binaries built. No whole-suite or stable end-to-end wall benefit is claimed.

Reproduce by copying the three corresponding focused test files into the patch-applied source, then run:

```sh
go test -short -run '^Test(B5BlockedRoundTrip|DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|DF23RebalanceRecodeOffload|DF45ProducerIdentity|MA2193SignedRemoteCompactIndexHoldout|MA2198SignedBlockedPrefetchPlanning|MA2209SignedRemoteDiskWriteScratch)$'
go test -race -short -run '^Test(B5BlockedRoundTrip|DF23ReadIndexParse|DF23RemoteSpan(Raw|Blocked)|DF23DiskCache(Restart|Eviction)|DF23RebalanceRecodeOffload|MA2193SignedRemoteCompactIndexHoldout|MA2198SignedBlockedPrefetchPlanning|MA2209SignedRemoteDiskWriteScratch)$'
```
