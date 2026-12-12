# MA2236: Prepare a verified singleton offload from the existing PUT buffer

Apply `df81-offload-small-singleton-proof-buffer.patch` to pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. The clean engine ID is in the qualification receipt. For one pack no larger than 2 MiB and within the existing single-PUT limit, use the otherwise-required upload buffer once. Verify the pack/index and build its read index from the exact upload byte slice. Keep the original independent origin size/full digest readback and existing sidecar/stub verification. Do not retain the whole input buffer after PUT. Bundles, oversized and multipart paths remain stock. No format or network traffic changes.

MA2235 matched all 30 complete applied artifacts against stock, including cold LZRC history after reopen. Its isolated local read-byte ratio was 0.250× for the raw-single fixture and 0.329× for LZRC, while wall medians changed about 4% and sampled heap was mixed. This is not a physical SSD I/O or overall upload latency claim. This clean test covers real buffered, bundled, and oversized inventory, matches two independent clone images and preserves verified origin bytes and exact source objects.

Copy `ma2236_test.go` to the patch-applied repo and use the MA2230 focus/race matchers with `MA2236BoundedSingletonOffloadExact` in place of `MA2230LocalReadIndexBuildExact`.

Qualification: 7 focused tests, 6 race tests, both Linux builds, producer identity, and zero-fuzz patch application. The checked oversized fixture uses 6 existing fallback objects and 2 actual eligible objects.
