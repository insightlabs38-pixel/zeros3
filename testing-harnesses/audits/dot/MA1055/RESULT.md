# MA1055: fold redundant exact NRC estimates

Advance clean qualification. Independent fused four-configuration histogram, reverse-pass context reconstruction without a temporary n-byte vector, and direct final decode-table population. Every score Float64 bit, encoder byte and reconstructed word matched on width/entropy controls and one pinned real late-checkpoint tensor window (55 distinct cases).

- Fused histograms derive the single-context counts from the four-context counts, but preserve the original entropy summation order and candidate tie-breaking. Isolated encoding ~0.40× early control on the real 128 KiB window and 0.66–0.72× on synthetic sparse/wide cases. A/A varied on the real run. No full model-store CPU claim.
- Avoiding the context array removed 65,536 B per 65,536 words, with ordinary shapes essentially flat in time. Combined real allocation 535→461 KB; synthetic reductions ~73 KB.
- Direct flat decode setup removed one intermediate 8.5 KB and three allocations for the measured codebook shape, with modest/variable time. Keep exactly the same normalized table and serialized stream.
