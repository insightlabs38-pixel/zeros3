# MA3013 · Preferred integrated DF92/93 audit portfolio

[sealed-df9293-portfolio-reachability-catalog-export.patch](sealed-df9293-portfolio-reachability-catalog-export.patch)
applies directly to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`,
engine `bcdd973656f44d850732d9949b40186f7c7b0b07`. It combines
MA3009 and MA3010, replacing rather than stacking their patches.
Verified producer closure and original disk and wire formats
are unchanged. Physical read reordering, smaller scratch, compact
inventory and the separate sparse delta change are excluded.

See MA3001 for the exact signed serving holdout, MA3000 for
catalog allocation, and MA3007 for 108 exact whole exports.
They are separate workload measurements, not a new performance
claim from combination.

All 24 normal and 24 race groups passed, including archive
signed36+ranges36, abrupt regroup signed96, hash parity30,
full and delta restore, export failure, and DF92/93 integration
per phase. Source reapply and both Linux architecture builds
passed. No full root-suite rerun.
