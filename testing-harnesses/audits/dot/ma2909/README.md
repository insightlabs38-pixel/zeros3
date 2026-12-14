# MA2909 · Qualified DF91 grouped authority bundle

The single clean patch combines seal/index reservation, fused seal
writes, adjacent older-group membership deduplication, bounded raw
and typed reclaim scratch, and no rewrite of fully-live record-only
groups. One regenerated source stamp; existing producer closures
unchanged. This does not change the format, validation, flush order,
or footprint policy for stale or tomb-bearing groups.

Three real ext4 fixtures reproduced exact native sealed/group bytes,
history and same retiring survivors with 256 byte-exact signed ranges
in each normal and race run. Thirteen focused tests passed in each,
including cross-process and online maintenance, incremental versus
full reload accounting, active reclaim, group fault behavior and
producer identity. Linux amd64 and arm64 builds passed.

Apply `sealed-df91-group-authority-audit-bundle.patch` to read-only
DF91 `9bbd2c9effb105864808a303958a8ee83587a633`; do not stack
the independently published patches or the locator stamp. Individual
benchmark gains are scope-dependent and not additive. Reproduce via
`bash ma2909/run.sh`; all three exact oracles are in `raw/byte-proof.txt`.
