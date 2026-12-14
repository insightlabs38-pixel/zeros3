# MA3063 · Qualify gated fused reservation against an exact stock encoder

MA3058's fused Grow arm cut allocations 26–57% on all 40 multi-frame
holdout pairs. The unmodified single-frame lane had noisy CPU samples,
so no general throughput claim. Build a no-toggle patch for four or
more frames only, plus a stock encoder oracle extracted byte-exactly
from DF94. Compare production and stock bytes, references and copy layout
on archived/unpacked controls under normal and race. Verify exact reapply,
producer identities, and both Linux builds. No framing policy change.
