# MA352: Size verification scratch and reuse increasing entry order

**Selected on MA351.** Compute the largest actual verified record run while constructing the unchanged run list. Each verifier worker allocates this amount rather than the generic run-plus-maximum-chunk bound. In the independent header checker, the validated pack layout has already established increasing, contiguous record offsets. Visit its slice directly rather than allocating and sorting a parallel ordinal vector. The dictionary branch, window geometry, and lowest-index error precedence are retained.

In the 65,536-row native fixture, raw proof dropped 524,288 B/op for both implicit and borrowed indexes; the latter went from 2,411,680 to 1,887,392 B/op. The header traversal dropped 262,144 B/op (4,982,080 to 4,719,936). Separate scratch-only and order-only controls attribute both differences. Timing was mixed; this qualifies allocation savings only.

The independent comparison tested empty, tiny, run-boundary and maximal record shapes and earliest-error parity with two incorrect generated headers. The composed source passed focused race tests for both old/new proof arms, native inventory and exact layout boundaries, plus standalone vet/build. The scan still proves all original fields and payloads.

Apply selected.patch to exact MA351 raw source 8895279fdaf4d87aee6f4948236991a852afd8092586cca5d5ce8a9665016522. Result dbf9fc0984c7763406924c68fb66da0f2429da1717e679bb252f402e99c83f99. The three independent comparison patches apply to MA348. Compile the provided test files with zeros3.go, point MA347_NATIVE_PACK to the MA344 generated native pack, and run TestMA351, TestMA352 and their benchmarks across stock and variants.
