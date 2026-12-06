Full primary PDFs are recorded by page count and SHA-256. These designs
are inspirations and characterization, not reused implementations.
- [Learning-Augmented Heuristics, OSDI 2026](https://www.usenix.org/conference/osdi26/presentation/xia), §§2–5: a cheap critical path can coexist with slow, periodic adaptive policy control; do not run a model on each cache hit here.
- [Merlin, OSDI 2026](https://www.usenix.org/conference/osdi26/presentation/li-liujia), §§3 and 5–7: distinguishes recency and popularity, with staging/filter controls and workloads whose optimal policies differ.
- [Caching Policies based on Object Sizes, Oct. 2026](https://arxiv.org/abs/2610.21035), §§2–4: packet/byte and object-hit objectives diverge with variable-sized entries; local policy here adds calibrated producer cost and protects current-pass working sets.
- [Why increasing the hit ratio can hurt cache throughput, QUESTA 2026](https://www.cs.cmu.edu/~harchol/Papers/QUESTA26Caching.pdf): measured implementation cost and contention can reverse conclusions based only on hit rate.
- [SIEVE, NSDI 2024](https://www.cs.cmu.edu/~rvinayak/papers/sieve-nsdi24-simpler-than-lru.pdf): low-cost visited-bit control. The replay's second-chance approximation is not SIEVE and is not a claim about its reported results.
