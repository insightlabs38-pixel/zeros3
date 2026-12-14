# LR856 · Compact prepared programs and charge only admitted work

[ZipLLM (NSDI 2026)](https://www.usenix.org/conference/nsdi26/presentation/wang-zirui)
shows the upside of preserving exact structured deltas rather than
storing general-purpose intermediates. Its tensor-specific codec is
not a general object-store replacement. [Stream-Informed Locality](https://www.usenix.org/conference/hotstorage12/workshop-program/presentation/shilane)
illustrates that limiting the active base context can control work
without discarding exact recovery. The related choice here is which
already-matched operations to keep warm, not how to change a stored
delta or a candidate's score.

The model counts 56-byte full descriptors and 16-byte compact ones.
Across 2,048 synthetic work lists, a reserve-on-admit cap never used
more bytes than allowed. Counting rejected work against the cap
stranded it after an oversize provisional trial. The model compares
descriptor metadata and potential rematch only; it is not heap, RSS,
target-buffer retention, or elapsed CPU. Keep exact replay as the
gate before adopting any work-retention policy.
