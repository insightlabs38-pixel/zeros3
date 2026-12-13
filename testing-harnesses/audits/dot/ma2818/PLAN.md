# Composition qualification only

Do not stack the generated seals. Reapply the already qualified MA2810 patch
to the pinned owner, verify its exact source identity, and transfer its bounded
builder functions into a clean owner. Apply the independent segment footer
reservation, regenerate the combined source stamp, and check that producer
closure digests are unchanged.

Compare compressed format 1 and dense format 2 full published-pack SHA-256s
with MA2808. Compare format 1 and format 2 native segment seal full-file hashes
with MA2811. Require exact signed reads, focused normal/race tests with reader
and sealer controls, and both Linux builds. This does not add either prior
benchmark's timings or percentage savings. No product merge or deployment.
