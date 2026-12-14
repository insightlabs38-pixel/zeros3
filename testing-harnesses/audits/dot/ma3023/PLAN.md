# MA3023 · Avoid undersizing wide warm snapshot descriptors

The uniform 64 KiB buffer reduction in MA3008 saved allocation
but slowed broad legacy descriptors. Try remembering the size
of the exact descriptor bytes already recorded in each memo.
Use that only for sizing the fresh hash scratch: small frame
≤64 KiB uses the existing page bound, large frame keeps
256 KiB. Same checked-byte limits, SHA and page verification;
a memo's size never authorizes reuse. Compare paged, legacy
and real mixed catalogs, including short/large scan order and
same-ID replacement. Hold the default if mixed or wide lanes
regress materially.
