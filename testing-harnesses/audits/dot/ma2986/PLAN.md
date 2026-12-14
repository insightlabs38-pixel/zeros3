# MA2986 · Qualify compact DF93 root ordinals without experimental dispatch

Replace only the duplicate root-descriptor slice in the current
query. Retain the ordered immutable current/history/upload/
snapshot inputs with an int32 manifest ordinal vector. Manifest
IO, hash verification, damaged-root behavior, preexisting root
string identities, sorting and exact membership stay unchanged.

Start from exact integrated DF92/93. Remove the test selector
and old duplicate implementation; leave no production flag or
wire change. Verify existing full membership oracle variants,
held/foreign roots, concurrent signed reads, snapshot memo,
stats, seal/restart, producer closures and both Linux builds.
Keep separate from the held loose-discovery experiment.
