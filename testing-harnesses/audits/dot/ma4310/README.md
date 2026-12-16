# MA4310: clean bounded scratch in raw pack-index sampling

One change on the frozen DF110/111 owner reuses transient reader,
index and digest-selection scratch for the eligible raw sampler.
It neither changes persistent layout nor retains scratch in a
shared cache. Original standalone callers retain fresh scratch.

Three direct samples on four packs compare exact counts and raw
sampling decisions to fresh scratch. Full real Repack uses the
same plan/receipt and returns exact signed objects after reopen.
Normal and race checks passed, including the one clean producer
stamp on the native owner; both Linux architectures compiled.
Forward and inverse patches reconstruct the exact engine blobs.
[MA4306](../ma4306/README.md) measured the allocation effect;
this standalone qualification does not claim a speedup.
