# MA4868: qualify catalog-only selective decoded pages
One pristine DF123/124 source/producer stamp. The selector lives only on
signed snapshot listing's catalog scan. It doesn't even allocate a
decode memo on a verified warm hit or any legacy frame. A scan-local
hint starts admitting only after eight early confirmed repeats; otherwise
drop the hint after 128 verified pages. Bounded decoded memory, never
skip page reread, hash or exact tree/portable-frame checks.

The patch is deliberately separate from MA4846 warm scratch; both touch
catalog plumbing, so compose from pristine with one stamp if integrating
them together. Likewise MA4858 touches the walker. Require MA4862 mixed
and late proof, new cold/warm signed bodies, exact current page refusal,
focused memo/graph/retire-all controls, race, dual Linux and exact
forward/inverse. No production defaults inferred from pure models.
