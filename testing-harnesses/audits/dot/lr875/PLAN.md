# LR875 · Read cost of exact packed cache entries

Use the actual sealed and loose cache frames materialized by LR873.
Compare one open held per compact container with one file open per
loose entry. Preserve existing CRC, key, decoded-size and DEFLATE
checks. Hold codec selection fixed in each pair. Test a sparse
16-key random working set and an all-key shuffled sweep; measure both
after independent proof warms file and CRC state.
Count opens and read bytes, reporting index initialization separately
from repeated reads. Native filesystem page cache is not controlled:
these are local warm comparisons, not cold-device or optimizer wins.
No format or production patch.
