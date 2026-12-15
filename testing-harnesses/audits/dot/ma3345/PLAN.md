# MA3345: skip building a selector copy when KeepLast protects every row

Port only the fully protected shortcut from MA3330 to DF103.
The optional age filter can reduce the candidate pool, not
increase it. Do not use the sorted-slice borrowing prototype:
it changed backing-array ownership for little reliable benefit.
Check ordinary selections and strict age comparison, no journal
frames or history changes through apply/reopen, exact inverse,
ordinary/race and both Linux builds.
