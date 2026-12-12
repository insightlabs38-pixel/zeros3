# MA2117: normalize generated source blocks with one copy

Pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
When both generated stamp blocks are present and disjoint, size a
single output precisely and copy the three remaining spans. Keep the
original sequential removal for missing/overlapping ranges. Inputs
aren't mutated. Lexing, token encoding, exact SHA-256 input, and trust
checks are unchanged.

MA2115 measured 22.26→16.06 MB allocated per source verification on
the pinned 4.98 MB input, with exact digests on every variant.
Verification is memoized once per process. The separate hash-write
batch experiment was mixed and is not included.

Qualified engine: `ce2ad287bed0b5d90e18fdc9e24a8415b19a2313`.

Full normalized byte comparison includes the actual engine source,
missing/partial marker cases, reversed order and overlap. Five focus
and three race groups, exact release proofs and signed lifecycle,
fresh pinned application and Linux amd64/arm64 builds passed.
