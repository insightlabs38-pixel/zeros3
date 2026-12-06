# Sources and applicability
- [MINOS, FAST ’27 full spring prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf), §§4.3–4.4. Its adjacent-stream clustering measures deviations in written/invalidated byte histories, then merges down to a stream-count limit. Our much smaller analogue merges only one eligible pair of tails from adjacent lifetime classes, using causal byte-epoch and per-pack prices. It is not their cost model or an implementation.
- [DOGI, FAST ’26](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf), design and evaluation. The penalties of fine-grained placement and errors in predicting invalidation motivate an independent release/pin regime, where a root's later extension is revealed only at its announcement.
- [TapeOBS, FAST ’26](https://www.usenix.org/system/files/fast26-wang.pdf), §4.3 and Figure 5. Its asynchronous disk buffer makes lifetime batching possible despite limited tape drives, while deadline-aware restore scheduling protects the read side. We keep same-epoch publication and do not compare flash or tape speeds; durable buffering is the natural next experiment if strict tails stay too small.
- [DisCoGC, FAST ’26](https://www.usenix.org/system/files/fast26-bian.pdf), §4. The backend can discard contiguous stale areas while retaining live data. ZeroS3 immutable pack identities do not expose that mechanism; every row here is still validated and relocation produces complete packs.
- [LR7](../LR7/README.md), [LR24](../LR24/README.md), and [LR125](../LR125/README.md) are the ZeroS3 evidence this extends: known-class isolation, source-budget feasibility, and the cost of a real inventory reopen, respectively. LR126 does not change the DF17 archive dependencies, repack publication, reader leases, or remote protocol.

## Price units and guard
The merge benefit is a configurable byte-equivalent charge per pack per
epoch plus saved filesystem rounding, for the times both old tails would
be live. Loss is live-size-weighted separation of known expiry times. If
enabled, the first-rewrite guard subtracts twice the marginal *forecast*
rewrite bytes, a two-epoch preference, not a fitted cost. No price is an
S3 bill, expected RTT, or direct conversion from the CPU ledger.
