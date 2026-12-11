# LR526: what remains expensive when historical journal bytes are already verified?

- Pang and Wang, [SIGMOD 2026](https://cs.purdue.edu/homes/csjgwang/pubs/SIGMOD26_RaaS.pdf), separate replay computation from metadata checks in a disaggregated database. Their replay-chain tail comes from page materialization. ZeroS3 cursor polling is a different workload: first separate full open, frame scan and prefix hashing before deciding which operation to optimize.
- Shawger et al., [NSDI 2026, XLL](https://www.usenix.org/conference/nsdi26/presentation/shawger), reduce duplicate physical writes across TiKV's consensus and local logs. In ZeroS3 the immediate duplicate work is reads and SHA in one cursor operation, not separately durable replicas. Using the same SHA state for two prefixes need not merge logs or change durability.
- [FAST 2026, RubikFS](https://www.usenix.org/system/files/fast26-huang.pdf) sorts chunks in immutable images. Prior ZeroS3 LR514–516 already measured this direction for remote payloads. Do not reorder chronology-bound journal frames or repeat the earlier cold-payload experiment for metadata.

On unsealed history, let `B` be the beginning of a shared final hash
block, `P` the previous cursor offset and `N` the new offset. Once the
earlier whole-block hashes are reused, independent hashing reads
`(N-B) + (P-B)` tail bytes; hashing to P, taking the digest without
resetting, then continuing to N reads `N-B`. Improvement is zero
when P is already aligned; leave cross-block or sealed-tail cases
to the established path. This changes neither the digest definition
nor the need to validate the earlier frame boundary.

The first experiments separate allocation sizing (MA1583) from
this duplicated I/O (MA1584). Measure both the isolated work and
the user-visible cursor on fresh, checkpointed and sealed histories
before selecting a change. No remote replay service, format change
or external paper performance figures transfer to ZeroS3.
