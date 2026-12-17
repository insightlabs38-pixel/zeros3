# MA4632: exact membership from sorted remote bundle extents

The existing full signed verifier linearly scans the decoded trailer for
every locally referenced member. A genuine offload lists members in
ascending offsets. Audit a no-allocation index search that first proves
strict offset order, remains linear for small or sparse proofs, and
uses the legacy exhaustive equality path for unsorted or repeated
offsets. Keep full stream hash, exact member tuple and first error.
Property tests plus real signed offload and a constructed wide signed
bundle; measure roster CPU separately from full proof network costs.
