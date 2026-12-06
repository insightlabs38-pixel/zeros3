# LR129: A cheaper negative answer without a weaker positive proof
Compare the current 10-bit split-block Bloom locator with exact-table
confirmation behind three static peeling layouts. Build cost, retained
memory, measured false positives, exact query time at 0/1/20% positives,
and current OR-merge reuse all belong in the comparison. Keep native
SHA-256 equality as the sole positive authority and never install failed
or partially built filters. Study recent Ribbon and blocked-Bloom work
alongside binary fuse, distinguishing the lab's segmented analogue from
a production binary fuse implementation. Compare lookup-only Bloom gates
separately. No engine default is proposed by this checkpoint.
