# MA3442: physical quarantine footprint after bounded buffering
MA3438 reduced heap use but wrote a logical 32 MiB tail into a
fully allocated quarantine from an almost empty ext4 source.
Use a separate verified descriptor to discover extents only for
large allocated-sparse sources; keep exact original range bytes,
cap, file-mode publication, cleanup and dense fallback. Dense
inputs and unsupported extent queries must retain the already
measured streaming path. No new write to the live journal before
quarantine publication. Compare actual repair on sparse, dense and
forced-fallback files. This is experimental, not a portability,
power-loss or general percent-savings claim.

A direct descriptor test also pins the original offset, checks the
exact misaligned copied range, and verifies no staged output when a
filesystem refuses extent discovery.
