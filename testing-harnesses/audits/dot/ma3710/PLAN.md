# MA3710: independent DEFLATE plaintext read-ahead sizing

The exact STORED bound worked; archive DEFLATE has a
different index and must regenerate checked warm-up
plaintext. Current default requests at least 256 KiB from
the plaintext reader even for tiny compressed ranges. Price
otherwise identical seek offsets and predictor behavior
with no extra ahead or 64 KiB extra, only for ≤16 KiB
output spans resolved through a plaintext body. Keep
larger output and derived-child paths as controls. Exact
original compressed bytes, decoded units and logical
plaintext read bytes/calls, not implied physical I/O.
