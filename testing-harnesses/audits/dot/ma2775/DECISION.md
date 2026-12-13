# Seal grouped verifier extent reuse independently

Only agVerify itself reuses an at-most-2 MiB byte region. Preserve
all frame/decode/seal checks and issue ordering and the stock path
for larger groups. Do not include parser reuse or the other group
patches. Reapply without fuzz to the exact owner and regenerate
the official source marker, with every producer hash unchanged.

Require the exact MA2772 default-width whole-verify digest,
all ordinary B9 lifecycle and fault cases, a separate signed reader
control, the 56K ordinary history under the race detector, and
both Linux builds. The patch is independently reusable; retain
published MA2772 paired performance scope rather than extrapolating
from individual sealed holdout runs.
