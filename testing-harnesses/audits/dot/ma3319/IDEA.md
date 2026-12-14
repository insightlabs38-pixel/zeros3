# Follow-up: explicit descriptor projections for DF99 control traffic

MA3312 prices the classification request that the source router
uses before describing the same object again for transfer. The
destination precondition needs a different view: full identity and
ETag, not its chunk list. Do not cache and reuse the partition
result as the commit descriptor; retain current-version observation
during the actual transfer. Rejected or unknown items must still
take the existing full descriptor/fallback path.

If a prototype merits its own stage, make projection capability
additive and require an explicit response-kind echo and the same
named object/protocol validation. Keep full transfer descriptors,
payload proofs, preconditions, legacy/no-capability fallback and
publication order unchanged. Measure signed unchanged reruns,
wide manifests and mixed authoritative/plain stores. A modeled
wire advantage alone is not a validated optimization.
