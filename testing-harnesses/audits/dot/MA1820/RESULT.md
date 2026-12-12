# MA1820: skip only impossible outside-copy probes in exclusive raw repack

Held exclusively throughout native hot/raw replacement. If the loose chunk root is provably empty, a candidate with no packed locator outside the chosen sources need not go through the normal missing loose-file path. If a real loose record exists, use the original path; any outside packed locator still goes through full stock verification. No hash or validation removed and no equivalent change to online maintenance.

One native pilot pair per lane: on a packed-only source with 12,288 live chunks, allocated 43.46→37.36 MB (−14%); allocations 101,255→64,389 (−36%). 12,288 failed-lookups avoided, 2,408,528 replacement bytes unchanged. With a real surviving loose copy, the guard issued no shortcuts and both arms copied 12,287 records, as expected. Twelve signed ranges matched. Native timing is one pair per lane, not a speed claim. MA1824 covers the outside-packed control and safe scope.

Reproduce on disposable pinned DF79 by applying MA1815's generator then this one, gofmt, add the root test, and run `go test -short -v -count=1 -run '^TestMA1820OfflineNoOutsideCopies$'` with LR596 corpus and ext4 **GOTMPDIR**.
