# DF225 ideas (beyond the mission)

- A state's runs could ride the store's own representation (packs, dedup with the stream's chunks) by being written as file-tree generations;
  as ordinary objects they are compressed by packs but not shared.
- Dedup by id keeps every id for ever (most of a latest state's bytes in the lab). A declared horizon (ids older than the watermark minus H are
  forgotten) would bound it, at the price of a weaker, but still exact and stated, "once".
- Builds parse every line; a stream whose index kept the fields a state names (beside time and series) would let a build skip lines no state wants.
- Windows that slide or are sessions are other merge functions over the same runs.
