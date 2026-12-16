# MA4108: clean standalone CLR layout sizing

Exact pristine owner: DF110/111 aad58753eed8bee18da5e77d9fccb7a55d18a853.
This patch reserves the exact validated CLR layout entry count before
building the same output. It does not include the held body reserve,
token mask or row ownership. [Earlier MA4078](../ma4078/RESULTS.md)
measured 266.13 → 251.46 MB allocated on this replay, elapsed 3/5 paired
wins; no timings are extrapolated to the compiled patch.

Pinned 7,074,088-byte Roslyn and its actual managed components rebuilt
exactly with identical charged work. Focus 4/4, race 3/3, both Linux
architectures built, producer identity passed, and patch/inverse each
reconstructed the respective exact source. Independent source geometry:
40,910 methods, 40,910 distinct parsed body offsets, no opaque or duplicate
offsets, 256,672 token sites. Distinct offsets do not imply distinct
body content; [MA4138](../ma4138/PLAN.md) tests that independently and
includes three new official inert NuGet holdouts. No default promotion.
