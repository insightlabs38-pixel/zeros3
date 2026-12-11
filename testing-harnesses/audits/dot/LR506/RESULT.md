# LR506: admission policy against a 64-context cache

Shadow-replay eight deterministic traffic shapes with 12 seeds each, fixed 64 entries and two read-byte weights measured by LR505. Compare FIFO with LRU, SIEVE-shaped lazy eviction, a bounded two-hit ghost, and bounded aged frequency admission with/without read-cost weights. This predicts unique validated cache-miss bytes only; it does not model storage latency, simultaneous validations, locking, real tenant access, or global native-dictionary size mixtures.

The cost-weighted model reduced median read bytes in the ordinary skewed panel by 42% against FIFO (SIEVE-shaped: 35%; two-hit LRU: 24%). On scanning traffic, all three were close (roughly 11–12% lower). Cyclic just-over-capacity traffic exaggerated differences, and the two-hit policies doubled startup misses in a fitting cache even though every policy became identical once warm. No default is selected from workload models.

[SIEVE, NSDI '24](https://www.usenix.org/system/files/nsdi24-zhang-yazhuo.pdf) supplies the lazy-promotion control; [TinyLFU, ACM TOS 2017](https://dgraph.io/blog/refs/TinyLFU%20-%20A%20Highly%20Efficient%20Cache%20Admission%20Policy.pdf) motivates aged admitted frequency. The exact bounded counters here are a simple shadow policy, not either paper's full production implementation. Reproduce with `python3 model.py`.
