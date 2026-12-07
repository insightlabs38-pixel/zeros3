# MA364: Cold-index sharing in actual remote range serving

Rechecked the selected MA360 policy in the ordinary native range reader. The fixture writes, repacks, and offloads a 3 MiB object to a signed loopback backend. At each wave the packed data pages are warm but the exact local read-index entry is absent. An observation-only switch bypasses sharing in the same binary. Every client receives exact original bytes.

The extended panel alternates the two routes across eight waves per arm at 1, 4, 16, and 64 clients for each of two shapes: the same 4 KiB offset, and differing 4 KiB offsets in one indexed chunk. At 64 clients the same-offset median fell from 3 to 1 index read and 2.63 to 2.43 ms. For varied offsets it fell from 4 to 1 index read and 2.31 to 1.90 ms. At four clients elapsed medians worsened despite fewer index reads; the one-client probe still made one read. Ranges overlapped and the first 16-client panel had large outliers. No data GETs occurred during the measured waves, so these numbers do not predict cold network throughput.

This is a qualification follow-up, not a second engine patch. Use observation.patch on the exact MA360 engine, apply MA355's DF23 test migration, and run TestMA364NativeRemoteBurst. The initial and extended test files are provided separately; do not compile them together.
