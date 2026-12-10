# MA1103: clean independent compact serving candidate (staged)

Remove lab switches and helper dependencies. Use the existing serving-only derived cache and stock generic eligibility/eviction limits; keep uncached proof, ingestion and verification paths full and unchanged. Compact metadata remains digest-bound and selective, with a full fallback only if a field exceeds the projection. Qualify signed exactness, explicit layouts, independent Verify and strict producer identity. Do not bundle speculative synchronization or admission policies.
