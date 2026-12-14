# MA2998 · Standalone exact direct-count patch

[sealed-df9293-query-direct-counts.patch](sealed-df9293-query-direct-counts.patch)
replaces the MA2986 ordinal-only artifact; do not stack the two
stamped patches. Apply at DF92/93 close
`619728c8156c3cf814211c0eee9e356c83e35194`, raw engine blob
`bcdd973656f44d850732d9949b40186f7c7b0b07`. Exact reapply
and producer closure proofs are in raw/. Manifest reads still
run in their original physical order and verify the same bytes.
No layout, wire-format or persistent cache changes.

Independent exact tests passed normal and race, covering
duplicate root identities, real damaged manifests, repeated
multipart hits, snapshot stats and memos, concurrent
reachability, and DF92/93 integration. Each phase additionally
matched 36 signed reachability replies against independent sets
on official libarchive releases, and 36 signed ranges against
the original archive bytes. Linux amd64 and arm64 built.
No full root-suite rerun. MA3001 remains the mixed-serving
holdout; MA2989 remains the previously preferred combined patch.
