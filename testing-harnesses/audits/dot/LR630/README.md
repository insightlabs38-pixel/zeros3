# LR630 — verify bundle recall locality using signed reads

The [LR629](../LR629/) request model now runs as real authenticated
loopback GETs, not simulated source bytes. The prototype reconstructs
ordinary packs from the local stub header/index plus downloaded
windows, fsyncs them, runs the stock pack verifier and compares every
output byte against real stock recall. All acknowledged objects read
back afterward. It uses one 4 MiB download window, no bigger than
one existing scan window, and permits at most 4 KiB separator gaps.

| Lane | Actual stock → grouped GETs | Extra wire bytes |
| --- | ---: | ---: |
| 8 separate single-pack objects | 8 → 8 | 0 |
| 32 packs in five bundles | 32 → 9 | 24,156 (0.073%) |
| Quarter survivors in the same bundles | 9 → 9 | 0 |

Each row was confirmed with both 0 and 15 ms injected delay per
loopback range request. The timed candidate stages files; stock
also renames and syncs the live pack directory. The work does not
match closely enough to claim an end-to-end speedup. This prototype
ran first for each pair, and the public restore integration is
still separate. Preserve stock for sparse groups that cannot merge.

Related primary sources: [AITURBO, FAST 2026](https://www.usenix.org/system/files/fast26-hao.pdf)
shows how operation-wide I/O visibility enables scheduling above
individual requests; its accelerator fabric is not part of this
experiment. [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
measures how segment fetch latency affects full reads. Distinguish
request reduction from elapsed-time improvement: comparable
concurrency or a different bandwidth-to-RTT ratio can change the
relative result even when the byte counts are exact.

Reproduction uses the pinned DF79 Go package, with lr629_test.go
copied from LR629/ and lr630_test.go from this directory, then
go test -short -v -run '^TestLR630SignedRecallRanges$' -count=1 .
The tests create a separate local signed endpoint; no external
credentials or production buckets are used.
