# MA3463: exact clean aggregate scratch
Scope the receiver scratch in bulk fetch/upload by the smaller of
the existing maximum record size and the validated aggregate bytes.
The framing, signatures, digest checks, transport bytes and upper cap
are unchanged. Normal: eight groups passed; race: seven runtime
groups passed; both Linux architectures built from the exact patch.
The short gates intentionally skipped the configured aggregate
limit test. MA3469 separately passed that limit without short mode, in both lanes.
The original attempt receipts were retained when the selector counts
were corrected; completed native tests were not needlessly repeated.
