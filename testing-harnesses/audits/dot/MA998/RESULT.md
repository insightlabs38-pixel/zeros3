# MA998: qualify streaming executable restart table construction

Exact standalone patch against integrated DF65/66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Avoid accumulating all rewritten spans and instead emit the existing restart offsets from a bounded streaming union. The 64 KiB boundary convention, strict overlap, forward-only stock cursor, and 16-bit clipping are preserved. No change to instruction normalization, input checking, or representation format.

The earlier MA996 screen isolated 14.5% (PE) and 17.0% (ELF) less allocated memory over an already split writer. The clean patch was independently tested on stock Go CLI ELF and cross-built gofmt PE. Both canonical bodies and root IDs matched the pinned stock results, both whole images restored exactly, and 16 signed native ranges returned identical bytes. Ordered geometry cases and existing replay-edge coverage also passed. No timing claim transfers.

Native race-enabled proof, producer identity, DF64 span descriptor and exact reapplication passed; standalone linux/amd64 and linux/arm64 built. No full-suite claim.
