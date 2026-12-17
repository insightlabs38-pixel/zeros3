# MA4672: independently qualify ordered membership on resumed restore

Carry the native MA4658 cleanup choice to the exact DF119/120 owner.
Collect the already validated inventory paths in parser order only
when a resume checkpoint exists. Keep existing path ownership,
digest/length proof, checkpoint exception, actual removal order and
ordinary restore behavior. The walk advances the cursor without a
new hash map. Qualify signed resume, corrupt/missing artifact and
owner restore controls, normal/race, both Linux and exact inverse.
