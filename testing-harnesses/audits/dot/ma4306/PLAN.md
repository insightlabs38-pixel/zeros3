# MA4306: reuse validated pack-index scratch across raw repricing

The whole-repack MA4276 result established that sample-coordinate
allocations were a small part of the actual plan. The raw sampler
also opens, walks and materializes an entire validated index afresh
for each candidate pack. Test reusing the index entry array, scan
buffer and exact duplicate-digest table across serial 32k–65k pack
samples in one planner pass. Preserve every structural, checksum,
duplicate and published-name check and the same sampled payloads.

Factor the scratch in isolation, not atop the MA4260 mask. Use the
same frozen true dry/apply paired fixture for equal selected packs,
logical/stored bytes, ext4 reclamation and signed readback.
Hold the memory only during a sampling pass, with a bounded cap
and no representation or serving-cache change. If dry allocation
falls, measure how much survives real apply and both page states.
