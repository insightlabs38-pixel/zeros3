# MA4958: reuse tier paths; all active headroom checks unchanged

Pinned selector and space gate passed all five geometries, normal and race. The enabled test asserted every original tier-directory observation, including moving/failed observations and an out-of-range tier fallback. Kept plans and all deferral bytes/reports were identical. Directory fixtures are ext4; the pressure fixture injects changing observations and did not fill the disk.

With the floor enabled for 4,096 candidates, reusing path strings cut normal allocations 1.398→0.535 MB and wall median 6.009→4.356 ms (8/8 against both stock controls). Under changing headroom, kept/deferred counts stayed 1,672/2,424 and normal allocations 1.259→0.419 MB. Race verified exact output; its much larger timing spread is not a production win. A 7-candidate test is an effectively tiny change.

The second arm eliminates statfs calls only when the floor is **already** explicitly set to zero, under the same lock. It is not the normal/default behavior and this probe does not cover the full ballast lifecycle. Preserve separately; select the enabled path-string reuse for real pass validation. Neither alternative shares free-space counters across mount aliases, reserves money, changes policy, or caches live availability. Shared-domain budget accounting is a separate LR1216/MA4960 result.
