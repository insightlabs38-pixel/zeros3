# MA2332: clean compact verified-sidecar directory

Applies to DF82/83 `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`. Replaces each decoded 40-byte directory row with parallel 64-bit offset heads and data boundaries in one backing allocation. Kind and payload still come from the same verified serialized index. Binary search, cap-clipped payload slices, digest/path binding, index checks and read fallback contracts remain unchanged. No format, offload policy or cache-accounting change. Updated the existing parser tests to read the same verified entries through the new representation without dropping their checks.

MA2328 isolated the metadata gains; MA2330 qualified the experimental layouts against 17,280 exact signed reads with unchanged paired median traffic, not a repeatable end-to-end speedup. MA2332 removes the mode switches and the test-only alternate directories. It is a patch for later integration; upstream is unchanged.

Rebuild the immutable DF82/83 test base, then run `bash ma2332/run.sh`. The script regenerates the producer source stamp, reapplies the patch with no fuzz and compares bytes before running selected tests and native/cross builds. Confirm the phase receipts before treating this as qualified.

Qualified clean engine `eadd218e0ee5efa2c76b96f499baf263df7e41dd`: six focused tests, three race tests, both Linux builds, producer stamp check and byte-identical patch reapplication. No full suite.
