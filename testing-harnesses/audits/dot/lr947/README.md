# LR947: lifetime groups must price shared pins and open-pack space

[MINOS FAST '27 prepublication §3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf#page=3)
optimizes reserved space for ideal write amplification under bounded
physical streams. It explicitly does not guarantee global optimum.
[DOGI FAST '26 §3](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf#page=3)
distinguishes perfect-information placement, victim choice and limited
capacity. [Discard-based GC FAST '26 §§3–4](https://www.usenix.org/system/files/fast26-bian.pdf#page=4)
separates logical bytes from device writes and deliberately trades
per-range discard against compaction. Their discard primitive cannot
be dropped into an immutable digest-protected ZeroS3 pack.

The finite discrete histogram model partitions observed, sorted release
times into a bounded number of contiguous streams. A group with last
time T and total weight W pays T*W minus the weighted sum of times.
Prefix sums give O(1) cost and a small exact DP uses O(Kn²) time.
An independent enumeration verifies 13,059 solutions; a quantile-seeded
coordinate update misses this specific optimum in 940 of them. This is
not a re-evaluation of the paper's different trace/device experiment.

The separate synthetic pack replay counts each unique record's bytes
once and uses its last remaining reference, not its first version's
expiration. At epoch 22, all six held-out cases rewrote fewer survivor
bytes using two rather than three predicted streams, even while three
streams held less dead-space-time in six cases (ties excluded; use
the raw receipt). With only some long pins visible, the storage-time
benefit shrinks. Thus a lifetime oracle, fixed open-pack count and
current reclaim deadline rank policies differently. Zero rewriting in
some exact-final-release controls is not a result a live selector
can use: that last release is unknowable at ingest.

Keep LR296/LR297's real curl reversal on record. A future native trial
should start from complete root-to-CAS liveness and use actual allocated
blocks/pack writes, close-age limits, and signed surviving reads at
several expiry cuts. It should compare against changing only victim
choice. No new on-disk stream, default or discard mechanism is proposed.
