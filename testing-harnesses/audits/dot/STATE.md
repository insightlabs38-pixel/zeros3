# ZeroS3 Dot research state

- LR87 COMPLETE: bounded descriptor cache retained as an experiment, not selected. Synthetic interleaving benefits; normal repack and remote staging hardly change.
- MA143 remains preferred, source SHA-256 f9f6ead8d3c447286cf9ff51705f0819ae1751cf6081ffbe8d84d8f645bcbfc3, closed DF44 base f59a37a6a703ecfe893fb522540d822336de658b.
- Next MA144: audit lifetime and transient allocations in discard-only packed-copy proofs. Compare stored-input reuse and bounded decode-output reuse without changing returning readers or proof rules. Only audit/dot.
