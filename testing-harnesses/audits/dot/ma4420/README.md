# MA4420: immutable pack pre-order with fresh per-pass filtering
Exact order for open and retired slots, absent T0 membership, selected
candidates, changed pack snapshot, and duplicate compare keys (stock
fallback). At 32,768 slots, ten already-warm full-roster passes reduced
median wall ~122.6 to 23.8 ms and 5.02 MB allocations to zero; medium
exclusion was ~63.4 to 24.3 ms at unchanged 2.72 MB allocation. These
figures exclude initial sort and measure an isolated planning function,
not whole maintenance. Retains one immutable sorted index per current
cache. Preserve actual T0 and chosen checks even when the owner is quiet.
