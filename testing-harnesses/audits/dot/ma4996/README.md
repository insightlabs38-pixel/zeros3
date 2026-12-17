# MA4996: qualified ordinal-only quiet-pack merge

From pristine DF123/124, retain compact per-tier ordinal and mtime rows
instead of copying wide usage records and relooking up each timestamp.
Exactly the original stat probes, failed-stat order, stable ties, fixed
eight-pack window sums, reports and optional gain. No change to admission,
the physical pack writer or recovery. The isolated MA4986 result is not
a full maintenance timing claim.

Five normal and five race groups passed, including all 13 existing quiet
seal/merge crash cuts and the exact chooser over 20 real packs/160 bodies.
Two focused retire-all groups, both Linux builds and exact forward/inverse
passed. The arm64 retry used checked scratch after final ext4 copy failed;
the existing stamp, normal, race, retire-all and amd64 phases were reused.
Do not stack stamps.
