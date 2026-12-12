# MA2084: exact DF81 read-side portfolio
Pinned baseline `4074ce8cc838b1dfee37962979978d1adcefa1ea`, stamped
engine `dc22ad814717c76615ae7c1e3ae7244212e35a29`. Apply the single
patch instead of stacking the individually stamped MA2067, MA2070
and MA2078 patches; the portfolio already includes all three.

- Size the multi-segment dictionary copy once.
- Borrow a verified span for the narrow contiguous-pin case only;
  traced and other cases retain the copying path.
- Charge decoded frame backing capacity, retaining the original
  soft 8 MiB policy and sixteen-frame minimum.

Qualification preserves 144 release envelope/layout digests,
54 signed lifecycle responses, exact view/fallback invariants and
native 512-frame pressure/ejection replay including LZRC prefix cases.
Stamps were regenerated once; no on-disk format change. For impact,
use the separate MA2072, MA2081 and MA2082 controls: moderate cold
allocation reduction for dictionary views, lower held heap under
pressure, and a real CPU tradeoff for artificial reverse sweeps.

Both canonical Linux builds and all four race checks passed.
