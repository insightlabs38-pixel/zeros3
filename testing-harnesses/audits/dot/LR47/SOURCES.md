# LR47 primary full-text record

Opened and exported eight complete primary papers in the cloud browser.
The separately acquired source files match the page receipts in
[the artifact log](raw/pdf-receipts.txt).

| Primary source | Transferable evidence and limit |
|---|---|
| [Olmicro technical report, late November 2026](https://allenai.org/papers/olmicro) | Sections 2–4 and the checkpoint appendix document a 4:1 interleave of Gated DeltaNet and full attention, with pre-, mid- and long-context stages. Use comparable tensor roles across documented pinned stages, not a very recent model name alone. The release measures training and inference, not exact storage gains. |
| [Spectral Rank and Step-Direction Dynamics, November 2026](https://arxiv.org/pdf/2611.11752) | Sections 2–3 and Proposition 1 distinguish stable rank, fixed-energy rank and successive displacement alignment. Three selected OLMo PPO attention deltas concentrate spectral norm but take hundreds of directions to carry 80% of energy. Neither apparent rank nor magnitude implies inexpensive low-bit residuals. Compare actual bits under near and wider lineage at the native dtype. |
| [Learning to Be Truncated, November 25](https://arxiv.org/pdf/2611.34667) | Its construction preserves complementary directions while training a projected model, then reuses decompositions across deployment ranks. That is useful motivation for not conflating rank and representation cost. Accuracy after learned truncation is not evidence for omitting any original checkpoint bits. |
| [Adaptive, Matrix-Free Low-Rank Approximation, July 2026](https://arxiv.org/pdf/2607.06758) | Section 2 supplies independent random block residual indicators and separates computation block size from returned rank. An independent witness can combat sample aliasing, but their matrix-vector oracle may read the entire object. A few arbitrary byte requests do not inherit the Gaussian error bound. |
| [AdaCheck, FAST 2026](https://www.usenix.org/system/files/fast26-liu-weijie.pdf) | Sections 4–6 distinguish parallelism-induced duplicate states, temporal stability, and lightweight fingerprints checked against complete state. Replica/training redundancy is not model prefix or factor gain; use explicit no-structure, retained-base and persisted-record controls. |
| [Disentangling Geometry, Performance, and Training, ICML 2026](https://arxiv.org/pdf/2602.20433) | Figures 7–10 show that effective rank changes with training settings and is not a universal performance proxy. Their unembedding geometry is not the delta spectrum either; separate embeddings, projection roles, and training regime in the experiments rather than pooling. |
| [Behavioral Rate of Fine-Tuning, November 2026](https://arxiv.org/pdf/2611.06598) | The operational rate prices a serialized adapter for behavioral retention and varies by the base receiver. This experiment adopts the discipline of pricing serialization and conditioning on the predecessor, but uses exact reconstruction as its sole correctness metric. |
| [Checkmate, NSDI 2026](https://www.usenix.org/system/files/nsdi26-bhardwaj.pdf) | Sections 3–4 and the recovery evaluation exploit training-time gradients made available by synchronized data-parallel runs. Archive readers do not have that execution history; the test must keep all prior model state it references and measure cold reads plus exact bytes. |

Frozen [checkpoint/comparison configuration](sources.json) contains the
authors' published and verified commits. Source rows are selected before
weight acquisition; only bounded slices are downloaded.
