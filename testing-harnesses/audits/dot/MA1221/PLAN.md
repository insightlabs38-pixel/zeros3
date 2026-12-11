# MA1221: measure projected planning in actual signed short reads

Test the MA1214 projected endpoints on native DEFLATE/LZRC packs with
both constructed and release-derived text. Interleave six pairs of
sparse 4 KiB, 16 KiB and wider reads after each cold session restart.
Attribute whether the planner path actually runs, and compare exact
native origin bytes, requests, CPU and allocation. This is solely
a planning patch, not a parser cache, codec or format change.
