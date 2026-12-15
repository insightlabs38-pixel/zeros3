# Whole signed workload for prefix-worker allocation claims
Stage the exact MA3580 guarded prefix scratch as the only
test switch. Compare two independently repeated stock arms
and candidate in fresh completed stores per repeat. Three
lanes: raw upload followed immediately by complete; a
compressed upload with prefix deliberately settled before
complete; and four overlapping raw signed uploads at the
ordinary one-slot background limit. Report time, cumulative
allocation, naturally ready prefix rows and separate exact
post-completion GETs. No extrapolation from waiting for an
artificial prefix to production throughput. Native timing
never includes a payload generation or filesystem cleanup.
