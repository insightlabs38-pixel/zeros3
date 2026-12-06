All four publisher PDFs below downloaded and extracted in full. SHA-256
and page counts are recorded in raw/. Benchmarks do not reproduce their
implementations or reuse their claims as ZeroS3 measurements.

- [SPIDER, SEA 2024](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.SEA.2024.21), §§1.1, 2.1–2.2 and Evaluation: interleaved rank layouts and sampled/predicted select; uses PDEP/TZCNT for word selection on its tested path.
- [Orzo, SEA 2025](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.SEA.2025.23), §§3.2, 5–6: Elias–Fano encodes local index offsets within a hierarchy; select pays scan/word-search costs, and results depend on sparsity and CPU.
- [Hybrid bitvectors, SEA 2026](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.SEA.2026.12), §§3–5: 256-bit blocks use local minority, run-length or plain encoding and an explicit select implementation tested on PLCP and BWT. Local byte vs wide groups here borrow the adaptive principle, not its encoding or benchmark.
- [Sample trees, ESA 2026](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ESA.2026.8), §§2, 4–5: packed two-/three-level samples and bounded local work; evaluates difficult bit distributions and dependent latency separately from loop throughput.
