# MA1177: keep tier status on the native binary live set

**Decision: qualify the direct status candidate; not an apply optimization.**
Catalog status was byte-identical as JSON for real curl/nginx file
fixtures with 32 loose chunks and four warm packs, and from a hand-built
hex-compatible receipt. Six signed reads and both deep store checks
passed. Rebuild, tier movement and pack contents are outside this measure.

| Native scope | curl CPU / allocation | nginx CPU / allocation |
|---|---:|---:|
| Status bookkeeping, use binary live set only | 0.329× / 0.117× | 0.433× / 0.246× |
| Full scan + status, binary throughout | 0.811× / 0.737× | 0.940× / 0.752× |

Four paired rotations. End-to-end nginx timings cross parity
(0.706–1.024×), so no general CPU speedup claim. Avoiding unused loose
classification alone has effectively unchanged allocation in both
fixtures. The substantial saving is eliminating the hex map round-trip;
the tidy direct walker in the combined variant only makes it explicit
that this report counts total loose bytes.
