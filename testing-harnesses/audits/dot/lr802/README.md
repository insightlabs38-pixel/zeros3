# LR802: Retention cohorts with a fixed open-pack budget

[MINOS, FAST '27 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-guo.pdf)
separates observed virtual invalidation classes from scarce physical write
streams. [DOGI, FAST '26](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf)
uses future invalidation only as a comparator and separately measures online
placement and relocation. These operate on mutable block workloads. In a
deduplicating store, an individual root's expiry need not invalidate any
particular chunk; the last reference, including a later pin, determines that.

Replay the exact existing LR737 CDC IDs and lengths of six official curl
releases, in both saved encoded and decompressed tar forms. Add a specified
two-release retention window, then two controlled pin scenarios: pin selected
roots at arrival or alias existing bytes later. Compare one FIFO head, known
root roles, a lightweight online lifetime median by role, and a future-aware
comparator. Hold pack target, rewrite ceiling, victim policy and (in the
equal-budget rows) total open-head occupancy cap constant. The online variant
sees expired records only; it receives no future pin or expiry data.
Three small tests cover resurrection, overlapping references and head sealing.

**Equal open-head budget and rewrite limit (both = pack target):**

| Archive case | Target | FIFO → role-separated modeled rewrite | FIFO → separated final footprint |
|---|---:|---:|---:|
| Ordinary encoded and tar | 1/4/8 MiB | same in each | same in each |
| Tar, pins known at arrival | 4 MiB | 2.79 → 1.94 MB | 77.31 → 75.68 MB |
| Tar, pins known at arrival | 8 MiB | 4.23 → 2.30 MB | 77.69 → 75.95 MB |
| Tar, later alias pins | 4 MiB | 2.29 → 1.41 MB | 101.29 MB both |
| Encoded, pins known at arrival | 8 MiB | 8.24 → 4.11 MB | 17.57 → 13.16 MB |

At 4/8 MiB the tar known-pin lanes add two pack touches among the surviving
roots. Later alias pins mostly destroy the footprint benefit. The online
median adds no value beyond fixed roles anywhere in this six-release replay.
Giving multiple heads more aggregate space can change outcomes, so those
rows are separate. The future-aware comparator is not a theoretical lower
bound and sometimes worsens one objective, even when it improves another.

The model charges CDC body lengths, not compressed pack bytes, headers,
block allocation or real I/O. It uses the established digests but does not
execute ZeroS3 lifecycle operations. No production change. A useful holdout
would use actual record sizes and a second history, require identical
retained objects after prune/reopen, and measure pack reads before any
default recommendation.
