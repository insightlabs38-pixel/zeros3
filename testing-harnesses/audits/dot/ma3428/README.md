# MA3428: sealed active-segment repeat shortlist
Standalone DF104/105 patch on `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
It narrows the full-digest repeat map to entries sharing a repeated
filter bit. The scan validates and hashes every payload as before.
It retains exact record order, first-repeat cut, verified prefix and
publication-unit trimming; no layout or format change.

Six ordinary/five runtime race groups passed, including four actual
segment shapes with an independent known repeat, old owner recovery,
live shared seal and partial journal groups. Both Linux builds and
forward/reverse checks passed. [MA3422](../ma3422/README.md) prices
full warm segment scans: allocation median 19–30% lower. This is
not a measured whole-store or cold-I/O improvement.
