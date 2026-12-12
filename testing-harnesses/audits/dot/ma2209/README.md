# MA2209: Qualified hard-bounded remote disk-write scratch

Standalone patch against pinned DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Synchronous cache writes still encode the original page bytes, magic, and CRC into one contiguous buffer. Reuse up to four idle buffers of 16,392 bytes each (65,568 payload bytes maximum idle, not counting channel/object overhead). Borrowers never block on scratch, and nonstandard larger cache pages retain ordinary allocation. This is a memory/allocation change, not a format, durability, disk-space-reserve, or cache-policy change.

Evidence: MA2206 wider cold fill reduced scratch arrays from 478 to median 2; selected capacity-four lane allocated 12% fewer bytes in a paired median (6/7 trials). Both arms wrote the same physical cache image and used the same origin bytes. No stable wall-time improvement claimed.

Qualification: 7 focused / 6 focused race tests, exact signed cold fill and restart in each, identical persisted cache images within the repeated fixture, unchanged producer digests, Linux amd64/arm64 builds, exact zero-fuzz patch application. Copy `ma2209_test.go` into the patch-applied source and run:

```sh
go test -short -run '^Test(DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23DiskCache(Restart|Eviction)|DF45ProducerIdentity|MA2209SignedRemoteDiskWriteScratch)$'
go test -race -short -run '^Test(DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23DiskCache(Restart|Eviction)|MA2209SignedRemoteDiskWriteScratch)$'
```
