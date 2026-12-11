# MA1186: independently qualify the combined tier-maintenance patch

MA1179, MA1180 and MA1181 each qualify independently. For convenience,
compose only their semantic changes on the same pristine source,
normalizing away old producer stamp hunks and regenerating a single
new fingerprint. Require exact zero-fuzz application, unchanged producer
keys, and native normal/race checks covering planned moves, direct status,
one/many copies, existing adoption and interrupted lifecycle. A portable
build verifies Linux amd64 and arm64 once on the combined stack. Preserve
the independent artifacts; no change to other branches and no claim of
combined timing or offload behavior.
