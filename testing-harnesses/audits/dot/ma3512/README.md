# MA3512: clean signed bucket serving composition
Use this composed patch or MA3502 plus MA3506 as separate
source material; do not double-apply. The 2,048-entry guard only
moves an already-copied roster's sort. Direct XML still writes
one complete byte-exact response. No cached roster, disk or
wire format change.

Seven ordinary and six runtime-race groups, Linux amd64/arm64
builds, exact forward and inverse. Independent stdlib XML checks
below/at cutoff, 24 signed reads per lane during same-name
durable churn, exact reopen, extended date/escaping, existing
ordinary/VHost routes and producer-identity tests all passed.

MA3508 priced the same composition in signed LIST/HEAD/PUT:
4,096-bucket medians 56 to 26 MB allocated and 52–55 to 36 ms
cohort time, with paired controls and exact signed values.
No inference that independent improvements add on other loads.
