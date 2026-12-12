# MA2357: clean offload planner consuming binary reachability

Candidate port of the simple MA2354 mode 1: run the same authoritative scan with the same root observer and fail-closed check, then use its existing binary live set for full pack usage. Avoid materializing hex maps solely to parse the same digests back. Do not change the metadata retention predicate, the captured pack snapshot pattern, cohort policy, online budgets, byte verification or upload format. The separate targeted manifest-to-pack lookup is not in this patch.

The launcher checks the pilot receipt, stamps producer checksums, verifies exact patch reapplication, and runs focused lifecycle, real mixed metadata/data, race and two Linux builds. No qualification is claimed until the receipts are present.
