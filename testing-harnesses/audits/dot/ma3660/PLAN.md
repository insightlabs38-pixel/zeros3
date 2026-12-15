# MA3660: bounded fallback for sparse ordered prune emission

MA3654 won around 6–16x on large sparse cases but regressed
dense and clock-step cases. Compare a fixed stack for up to
16 matching keys to scaling the cap (up to 256). On crossing
the cap return to the original hot path with untouched map
headers and original accounting. Price 1/16/17/64/256 present
rows, sparse random distribution, dense, disordered cutoff,
and real sparse and dense paths, including reopen. Reject a
route if its losses swamp savings or if it enlarges format.
