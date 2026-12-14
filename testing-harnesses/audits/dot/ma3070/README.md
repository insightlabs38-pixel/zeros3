# MA3070 · Qualified private iterator scratch for grouped LIST

Apply `sealed-df94-list-iterator-scratch.patch` separately to DF94-close
`2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Candidate Git blob
`bb3a50e2277082811add15eb742fc22cabac0a23`. Do not stack it onto the
other stamped DF94 patches. This is not included in MA3067.

Only the table iterator's private key scratch survives repositioning.
The old page, row payload, and iterator/validation state are reset; each
seek follows the same checked load path. The LIST body, common-prefix
seek threshold, wire format, cursor policy and cache policy are unchanged.
The qualified patch excludes the output-cursor experiment.

All 16 normal and the same 16 race groups passed, as did both Linux
builds and exact zero-fuzz reapply. This checked 1,206 seeks across seven
actual namespace pages, a real failed page read and subsequent reset,
signed delimiter pagination, exact DF68 responses, and producer identity.
MA3068's dense 44-group method used 14,544→6,800 allocated bytes;
not a wall-time or signed-tail result.
