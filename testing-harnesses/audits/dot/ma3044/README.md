# MA3044 · Read-only DF94 source checkpoint

DF94 closed on `research/next` at `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Its comparison with the previous integrated baseline changes exactly two root Go files. No-fuzz reapply matched both Git blobs (engine `5b26f4bbe9120694084db55cb7cb761681b8af66` and new tests `0e629827b7ff86a9b316fd4e019c23374a361a00`). Owner branch untouched. MA3039 remains a patch against DF92/93, not a qualified DF94 port.

DF94 reported improved matcher execution and mixed windowed results. The fast suite failed only the pre-existing DF92 concurrent inventory test. The actual failed assertion was “no loose chunk reclaimed by the scheduled passes,” not an incorrect offered file or an untracked one. MA3045 isolates writer readiness from the concurrent audit before drawing a correctness conclusion.
