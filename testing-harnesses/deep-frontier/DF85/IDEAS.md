# DF85 ideas (future only)

- Lifetime grouping of user writes: the dead-byte share of byte-hours (27% at MaxLivePercent 50, 15.5% at 90; raw/reclaim.tsv)
  bounds what a SepBIT-style class split of ingest could win, e.g. a second active segment for versions of keys
  overwritten recently (lifespan of the invalidated version as the signal). Write-path change; price it against DF83/DF84.
- Carry-time split of current vs history-only records (the latter die at retention prunes) into separate output packs.
- MaxLivePercent 75 as an operating point: +11% writes for about -10% further byte-hours on skewed churn; needs real traces first.
- Merge fan-in 16 halves merge rewrites on tiny stores (now about 40% more device writes) for a higher small-pack ceiling.
