# MA3146 · Qualify release of the final warm-block scratch

MA3127 verified the exact consumer boundary independently in race.
MA3136 confirmed the real cold-planning case on curl and CMake:
96,208 and 369,152 raw descriptor bytes were still referenced after
generation; primed plan-cache controls held none. Its paired graphs
were identical. Qualify the unconditional cleanup on the exact
DF95/96 owner separately; do not combine it with new compact formats
or capacity policy.

Re-run release materialization plus exact graph controls on the
clean candidate, requiring the scratch to be empty. Verify compiler
race, producer identity, DF53 reuse, DF96 behavior, both Linux
builds and exact reapplication. Descriptor references are not a
claim of freed RSS or a warm-cache benefit.
