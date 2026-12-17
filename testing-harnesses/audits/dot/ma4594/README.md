# MA4594: keep the prior registry readable on oversized updates
Registry read-back already refuses bodies over 16 MiB. Check the
same bound on the sealed next generation *before* touching owner
intent or sending the conditional registry update. This preserves the
previous readable generation on a size refusal; no limit or format
changes, and no change to remote proof or fence success steps.

The clean candidate's valid large in-memory roster was refused
with the owner struct unchanged and no file written, in normal and
race. There was deliberately no backend for that capacity test.
Six existing signed proof, registry, release, create-crash, and
takeover controls passed normal/race. Both Linux builds and an
exact inverse are sealed separately. No claim about current
production registry sizes, nor about earlier-staged unreferenced
artifacts in the caller.
