# MA4252 (experimental): don't compact records only to select at most sixteen

MA4236 ordinary shows sorting/prefix variants save large allocations on
partially live packs but both still move each kept pack entry during
liveness compaction. The warm half-live 65k case still trails the
incumbent. Keep original indices and record a one-bit eligibility mask
plus a cumulative sum per 128 original entries. Scan set bits only
inside selected blocks; never query liveness twice. If the pack exceeds
65,536 entries, use the already-tested control. The candidate is
read-only on the caller's vector and currently not dispatched by the
engine. Original index is only an internal duplicate identity:
same selected digest sequence, budgets, exact float bits and errors
are mandatory, including zero/rare/clustered surviving layouts.

Hosted model matched dense stable compaction at 16,385 coordinate
queries and visited at most 128 records per coordinate. It is geometry
only. Native qualification should factor actual liveness work, three
existing arms, reported allocation bytes and warmed/cold controls.
