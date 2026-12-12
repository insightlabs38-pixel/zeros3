# MA2312: standalone staged-index CRC reuse
Applies to read-only DF82/83 commit 0796cc9ed88035b0f0ab2eb330faddd6a65dd936, engine 649a7525f33c60466fbab33a24e5dac106814c97. The layout scan reports its computed index CRC after success. Staged verification still compares every canonical entry with the writer's expected entry; it still checks duplicate digests, expected body identity and both exact reread fixed regions. It uses the already checked CRC in constructing that expected footer. No bytes, checksum, body proof, SHA policy or storage format are changed.

The MA2307 A/B/A probe measured 25–30% lower process CPU for large metadata-only staged checks (the body had already been independently proved) and roughly 3–9% lower CPU for the full raw staged proof. These are verifier timings, not whole-repack speed. The broader boundary rationale is in LR710. Reproduce standalone qualification with bash ma2312/run.sh after MA2307.

Verified engine blob a3d21c5976de1ac3757ea0bd8e6029fbd82baa5c: six focused and five race checks, both Linux builds, regenerated producer identity and exact patch reapplication.
