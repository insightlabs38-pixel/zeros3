# MA3454: clean exact ranking portfolio with local posting views
Qualify the MA3450 local-posting cache together with the already
sealed MA3449 rank and map reserve. Cache only the slice headers
already looked up for a sketch whose width fits 16, leaving wider
sketches on the old second-lookup path. Keep the same score,
candidate order, eligibility and indexed fallback. Preserve the
exact complete-sort oracle, actual optimizer application/race
and the generated producer stamp. Alternative to MA3439/3449.
