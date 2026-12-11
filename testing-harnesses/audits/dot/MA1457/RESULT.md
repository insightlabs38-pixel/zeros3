# MA1457: release the DEFLATE destination without resetting twice

A stable forwarding slot lets the pool clear the prior caller destination explicitly. The count-only arm can also lease the slot's integer instead of allocating a counter per call. A separate Go1.27-pin-only arm observed the implementation's successful Close behavior; do not rely on that observation as a portable retention contract.

All 160 ordinary input/level combinations produced byte-identical streams and exact counts, and independently inflated to the original bytes. The inline count arm removed one 8-byte allocation per call. Its median time improved on the 180-byte and large controls and dropped 9.5% on 64 KiB text, but 4 KiB and 16 KiB were mixed/slightly slower. Simply skipping release Reset on the pin was not consistently faster.

This is not a strong enough change to a shared producer path without a complete migration/pack-pricing improvement. Keep the test-only experiment. The public [Go Reset contract](https://pkg.go.dev/compress/flate#Writer.Reset) supports reuse; the exact pinned Go implementation determines its present cost.
