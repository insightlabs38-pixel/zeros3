# MA4086: independent kind-8 model writer buffer reuse

The plane writer currently allocates a fresh raw input and fresh
plane image per serialized window even though forward reads own
both buffers. Test reuse of raw and output separately, then both.
Use pinned OLMo BF16 bytes plus byte, width-four/width-eight, tiny
and long-tail controls, with and without an in-memory content-addressed copy
base. Require exact source reads, output plane digest and original
plaintext digest, partial reads at external 4093-byte widths, and
unchanged EOF. Measure time and allocations, ordinary/race. No
claimed store-level gain until signed whole lifecycle qualification.
