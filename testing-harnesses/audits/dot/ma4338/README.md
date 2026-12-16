# MA4338: compact replication input with unchanged signed LIST

A narrower client-side XML shape keeps the only downstream
fields (name and size) while preserving root-name/numeric checks
and continuation failure behavior. Real per-object metadata still
comes through the same authenticated transfer path. No change to
the source server, wire response or enumeration-before-write.

Three signed pages, 2,048 real objects: 7.039 → 6.327 MB
allocated (−10.1%, six of six). Median process CPU 17.45 → 17.37
ms, only three of six, so no speed claim. Twelve-key control
allocates 56.27 → 51.93 KB; empty control is effectively
unchanged. Ordered keys/sizes, type checks and errors matched;
36 ordinary and six race measurements. Standalone clean proof
with original replication cases at MA4354.
