# MA4084: do not recount already-verified physical IL slots

The CLR decoder establishes exact table and distinct-body IL
counts before allocation, then recounts both for the combined
limit and IL again before emitting into the exact reserved slice.
Carry verified integers to those two consumers independently,
retaining combined body/signature budget and exact emitted count.
The ordinary encoder still uses its checked count path. Exact
plans and components on Roslyn, duplicate body semantics, owner
managed lifecycle, ordinary/race; hold if allocation savings
or replay timing do not justify the extra plumbing.
