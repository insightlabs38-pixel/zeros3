# MA2239: Integrate verified singleton offload with the remote source portfolio

Apply `df81-remote-source-and-small-upload.patch` to pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Result engine `4e1ffa2b430306a00dce56dfced02cd144b4770f`. This is the MA2234 serving/planning/index-construction portfolio plus the MA2236 <=2 MiB singleton preparation, with one source fingerprint from the combined engine. It does not include general multi-member bundle buffering, a wider singleton cap, lookup memoization, or modified cache/serving defaults.

Use this integrated diff instead of stacking individually restamped patches. It covers exact current and historical readback, sparse kept metadata, real multipart restart, exact raw/blocked/dictionary-free index witness, bounded singleton selection/oversize fallback, and the unchanged independent origin verification path. The small-buffer optimization primarily cuts file bytes supplied during offload; it is not an end-to-end timing or physical disk claim.

The runner copies the exact audit tests and adapts the read-index witness to the compact accessors, without altering the assertions. Focus and the two separate race scopes can be run independently as shown in the driver. All other user branches are unchanged.

Qualification completed: 18 focused, 10 serving and 7 offload race tests, Linux amd64 and arm64, exact patch application, and existing producer hashes; 286 measured exact signed responses per suite plus 150 independent read-index/table proof comparisons.
