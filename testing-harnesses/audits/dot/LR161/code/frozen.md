# LR161 proof-lifetime finite model
Two distinct bodies and requested digests, verified CAS and direct
unverified reads, borrowed workspace overwrites, detached copies and
a prior proof stamp. Evaluate a fresh hash, exact digest+generation
proof, source-only, requested-key-only, buffer-epoch-only and "a
read happened" shortcuts. Count reached states, not probabilities.
Scoped correctness question: a same-byte proof remains reusable only
while identity and lifetime remain intact. None of this implements a
real zero-copy proof or validates remote caching semantics.
