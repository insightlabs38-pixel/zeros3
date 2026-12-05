Ten full model archives match byte-for-byte on two real model families and
five planned geometries; scope includes mixed dtypes, permuted base,
exhaustive and structured modes. Native exact quant evaluations match in
five controls. Testing low legal samples and direct key-proxy also passes.

Window-major exhaustive planning needs only one target pass per window
geometry. Target logical I/O including encode on SmolLM2: 1,830,528 B to
784,512 B (112 to 48 reads); on Pythia: 344,064 B to 98,304 B (21 to 6).
Candidate counts, picked slot and whole archive bytes are unchanged.

The remaining work is ordinary full quantized archive qualification,
independently bit-checking every oracle score at multiple window sizes,
profiling a row-prefix bound separately, and testing the retained patch
under race and native signed/model-file lifecycle.
