# LR405: F16 exponent pair coding and frozen book storage

Hold. NeuralZip-motivated pair packing and frozen reference-book tests on official real Pythia-14M F16 tensors. Native independent FPE as incumbent, exact decodes on all supported experimental streams, controlled fallback for an exponent missing from a book. No model weights in publication.

- Pair-local coding at 4/32/128/256 KiB windows saved at most **0.06%** with exact table cost and per-window fallback. Earlier pair-local produced no material wins.
- Frozen scalar books, including once-per-tensor table and identity cost, changed warm aggregate size by at most 0.04%. An isolated 4 KiB read fetching the book costs ~0.9–1.0% more on both phases.
- Frozen pairs often lacked a target symbol; late 128/256 KiB had zero eligible held-out windows. At 4 KiB trained pairs cost 1.6–2.1% more including once-per-tensor book charge, and 2.6–4.8% more for isolated cold windows.
- No steady-state CPU claim: the test did not amortize compiled entropy tables, and byte economics/coverage in F16 do not warrant a new shared-chunk format. The held-out result does not generalize to the study's larger BF16/model-family mixture.
