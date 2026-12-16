# MA4278: request-bounded verified ZN7 suffix, no final-pull clone

MA4268's two size caps move the CPU/heap tradeoff, but they retain
suffixes for any internal reader, including background, whole, nested,
and at the final pull before a byte range ends. Scope the 256 KiB
candidate to the top-level actively served HTTP range only, kill the
carry at the explicit range boundary, and release on early close.
Never change full reads, background planning/proof/reads, nested
base bodies, signed bytes, or their authentication. Avoid a fresh
clone when no following output pull exists.

Use the exact frozen DF110/111 MA4254 roots, independently pinned byte
ranges and direct lifecycle inspections for first/last pull, canceled
reader, whole-body budget, background and all open dependency bodies.
Replay signed 4/128/512 KiB and whole controls against stock; simulate
broken sink through an early reader close, not an external target.
Normal/race, one pristine producer stamp, native signed rotated
comparison, both cross builds and exact inverse before promotion.

Initial ordinary lifecycle checks passed on both frozen fixtures (64
requests and 32 first-pull admissions per family, exact stock output);
the combined phase still failed because the separate CWD-sensitive
producer test was launched from the wrapper directory. Run producer
identity from candidate source only. Reuse the already authenticated
native and race binaries; do not recompile finished binary phases.
