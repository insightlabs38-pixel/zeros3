# LR405: paired exponent symbols and frozen F16 books

[NeuralZip (October 2026)](https://arxiv.org/pdf/2610.09916) reports reusable exponent codebooks, local adjacency gains from compound symbols and drift across training. Test those separately on ZeroS3's **direct** FPE path, not the LR403/404 ordered-residual path. F16 pairing yields no more than 1,024 possible symbols; BF16/F32 are outside this scope because their alphabets grow much faster.

Charge each local table and its raw-tokens stream. For a frozen reference tensor book, charge construction/storage once, a per-window reference, exact fallback for unsupported symbols and the bytes an isolated cold read needs. No model execution and same four immutable public Pythia inputs from LR403. Compare actual compressed bytes rather than Shannon estimates, exact roundtrips and small versus wide restart sizes. This is a lab stream, not a format commitment.
