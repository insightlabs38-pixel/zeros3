# MA994: qualify one executable unit lookup per cached image

Exact patch for integrated DF65/DF66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Replay validates every ordered unit row and duplicates as before, but retains only the exact hash-to-address map. The ordered parser return still exists for direct callers and its reference test; the decoder cache charge is intentionally unchanged. No archive format, normalization or reconstruction change.

The MA993 signed screen found 23–24% fewer allocated bytes for small reads on a fresh ELF representation cache, and 12–13% fewer on fresh Windows PE. Warm small reads were essentially unchanged. Those allocations are measured for the full local signed operation, not solely the decoder. No latency win claimed.

The clean patch passed 72 exact native signed ranges, two full restorations, exact roster-map comparison with the ordered parser, existing restart-edge coverage, producer-identity and DF64 descriptor race groups, and standalone linux/amd64 and linux/arm64 builds. It reapplies with zero fuzz and matches both tested files. The original attempt skipped two legacy fixture-building checks because the fixture clears the no-VCS flag and the temporary directory was in the checkout; `legacy.sh` moves only that validation outside the checkout. No full suite run.

Legacy follow-up: compiling the race-enabled binary and launching it directly with the fixture-only build shim allowed the legacy real-ELF/PE normalization test to pass. The separate optimizer/reclaim/reopen test did not complete within its 180 s guard (no assertion failure observed before the timeout). It remains unqualified and was not rerun ahead of narrower work.
