# MA656: sparse physical overshoot reproduced on stock DF55

24 exact native cache cases, ext4 scratch and two repeats. Direct native pressure at 4, 16 and 64 MiB crossed three slot placement shapes and compared independent st_blocks, charged bytes, checksum-checked last page and reopened accounting. Native full verification was separately measured on real signed-backend 24-pack layouts.

- Single-page-per-file: 64 MiB nominal, 63,715,704 charged and **79,605,760 physical bytes** (18.6% over nominal). The 4/16 MiB shapes also exceed cap by about 19%. Stride-four within a file also exceeds limit 9% at 16 MiB and 15% at 64 MiB despite the same logical occupancy as consecutive pages.
- Dense synthetic contiguous slots stay near charged bytes (<0.4% difference) and under all caps. All open accounts match the independent physical census, establishing a live accounting mismatch rather than a restart scan issue.
- Signed actual verification is not equivalent to the sparse worst case. At 4/16/64 MiB it had 3.74/16.24/25.64 MB physically allocated vs 3.85/16.41/25.85 MB charged; same 53.37 MB independently proven in each, exact current payloads. Native dense failure-to-save shapes are already conservative.

Confirmed scoped stock DF55 resource cap discrepancy, not data loss or evidence that the current verify path overshoots. [MA657](../MA657/PLAN.md) checks actual signed 4 KiB client workload before proposing a fix. Earlier MA202 physical receipts were on a historical audit overlay and their scan cost must not be assumed native on this newer path.
