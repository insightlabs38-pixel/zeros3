# MA3013 · Compose qualified catalog, reachability and export work

Extend MA3009 with MA3010's precisely scoped export-planner
region, after verifying it is the only runtime region modified
by MA3010 and that MA3009 still has the exact owner code there.
Regenerate one source stamp. Retest normal/race on catalog,
reachable roots, packed and delta restore and abrupt
publication, both Linux builds, and exact reapply. Do not
include the speculative sparse-only MA3012 stage in this
composition.
