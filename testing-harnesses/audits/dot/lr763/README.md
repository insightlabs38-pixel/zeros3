# LR763: hold out curl on real signed sync

The first signed end-to-end pipeline check used an 84 MB CMake
tar and an otherwise identical engine. Keep the same process,
client, and verification. Substitute the separately pinned
curl 8.24 release tar (26.2 MB), no retuning. If the cold or reused
path fails to beat stock A/A reliably, keep the prototype as
a researched option rather than adding a default.

All 18 signed arms validated exact contents, statistics, and
history. Warm medians 102.94/102.98 -> 90.50 ms (~12%) repeated
CMake's direction at roughly unchanged process CPU. Cold
147.62/169.53 -> 153.02 ms landed between stock controls.
The evidence is a repeat-sync opportunity, not a generic fast
default; destination existence alone does not prove full reuse.
