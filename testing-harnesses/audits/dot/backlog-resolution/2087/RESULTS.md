# Confirmed legitimate zero-new-byte placement correction; test-only proposal

Exact DF219 engine333791bd; actual native sealed pack and real native verified 2+2 protection columns. Native deterministic normal reference passed both arms:
- Fresh native relocation without an existing copy: 136,204 newly copied bytes, four final verified columns, exact reconstruction from either surviving group.
- Already-copied column retained and old redundant copy removed: zero newly copied bytes, four final verified columns, exact reconstruction from either surviving group.
- Both settle with zero new copies and no errors on subsequent sync. No parity re-encode, no new production logic.

The owner DF219 fast gate reported TestDF159Groups failing only on the assertion that nonzero bytes must have been copied. The observed native valid zero-byte path explains how that assertion may fail without violating intended placement or recovery. The prior specific failing run has not been replayed; 206 subsequent owner focused runs passed as reported. Do not call the whole fast gate clean.

Separate owner-test.patch removes only the invalid requirement that cleanup always copy new bytes, preserving all existing coverage of initial crowding, final spread, exact 4-file cleanup, settled state, and recovery of either group. Adds the deterministic native regression above (same source except name) requiring positive bytes when a fresh copy is necessary and zero if the valid destination copy already exists. This is increased coverage, not an engine change or qualification bypass. Owner test file exact blob9e709e48, no owner branch write. The two-arm direct reference was compiled/run independently; modified full owner suite has not been run in this resource-limited environment. Preserve as test-only integration candidate, not an additional accepted native patch.
