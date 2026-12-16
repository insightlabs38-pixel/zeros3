# MA4194: clean bounded Zstd histories and sparse short-frame heads

Apply only the candidate patch to pristine DF110/111
aad58753eed8bee18da5e77d9fccb7a55d18a853. This includes the independent
MA4160 bounded history/ring scope in a single producer stamp; never stack
the two. Sparse heads allocate only on a known complete ≤384KiB frame
when their table uses no more than half of dense head storage. On the
16th unsuccessful probe, migrate once and proceed with the ordinary
dense update at the same position. Original hash/chain/output rules;
no layout, wire, or partial restart limits changed.

Ten official writer frames plus explicit/concat/long controls exact; force
migration with genuine plaintext and compare every dense head and
indexed predecessor against stock. Two true native restart witnesses
(33 ranges) clean. 4 ordinary / 3 race groups, both Linux targets,
same producer profile and exact reverse. [MA4178](../ma4178/RESULTS.md)
contains the separate paired allocation measurements; no broad speed claim.
