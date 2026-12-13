# MA2492: keep first-demand order when dispatching planned page runs

Current whole proof already knows the sequence of read demand, but planned page runs across different remote bodies are dispatched in Go map iteration order. Observe only the first occurrence of a remote body in the existing bounded window and use that order at dispatch. Do not change page accounting, budget, merge rules, data reads, findings or grouping. Compare duplicate stock with actual signed loopback in tight and generous page cache lanes over both edited authentic release bodies and unrelated data; require exact complete results. Report actual request and byte variability, not a deterministic-WAN promise. Pinned new cbc3466 preview only.

## Result
All 60 reports matched; fresh reads and physical returned bytes stayed equal across arms in every fixture/cap. Ordered dispatch actually covered 10–16 multi-body windows per tight-cap candidate arm in median. At 4 MiB the generated-disjoint median was 45 GETs versus 49/53, while edited-curl was 68 versus 64/71. At 64 MiB counts tied exactly. Local wall results were inside A/A variation. Do not promote demand order from these pipeline tests.
