# MA3439: clean exact optimizer candidate shortlist
Use the bounded ranking from MA3432/MA3434 when a small selection
from a long score list can avoid sorting the full list. Preserve the
same exact score and direction of the processing-index tie-break.
Test against the unchanged wider-budget sort sliced to the same
budget, then real index scope, alias/older-base, publication generation,
cache corruption refusal, producer stamp and both Linux builds.
No change in encodings, selected candidates on a fixed inventory,
indexed lookup, pruning objective or on-disk format.
