# MA3420: hold size-driven segment roster reservation
Actual native scans matched all entries across four physical shapes
in ordinary and race lanes. No engine change. The separate append
model forecasts 524→188 KB on dense tiny rows at a 4,096-entry hint,
but 524→581 KB on wide-first rows at every hint. On the smaller
577-row native fixtures, a tiny-first hint can retain capacity for
4,096 rows, instead of 585. The first 64 records do not support a
robust estimate of the whole segment. No default change.
