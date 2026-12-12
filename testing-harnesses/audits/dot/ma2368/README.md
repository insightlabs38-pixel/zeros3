# MA2368: bounded sparse offload metadata lookup

Candidate on top of MA2357. For at most 128 manifest digests from the authoritative binary scan, look up each exact preferred pack and preserve the same ID across tiers. Skip dictionaries, retired/open records and absent digests exactly as ordinary usage. Above the threshold, or if graph-backed, use the incumbent full usage enumeration. Same verified scan, root observer, fail-closed gate, cohort membership, reports, remote verification and durable publication. No new format.

MA2359 isolated exact metadata-decisions across real locator runs and showed allocation spikes for dense point lookup. MA2366 showed two large sparse controlled store lanes where the limited mechanism merited clean qualification. This candidate includes the binary MA2357 patch, exact boundary tests on both locator layouts, real mixed inline/data lifecycle, race and Linux builds. No result is claimed before corresponding receipts.
