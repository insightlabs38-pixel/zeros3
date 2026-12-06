# Reproduce LR114

Go 1.27. Selected MA176 source SHA-256
6ac792a39350ad267c4da4f31698628e816e6fa304cb5b8ed5a138d9e382a192.
Run code/gen.py BASE | gofmt and use the result as zeros3.go in a
minimal module with code/*_test.go and LR108's put_test.go. Run
TestLR114 pinned P2/P4; code/summarize.py processes raw receipts.
Modes: 0 existing catalog, 1 verified summary scan, 2 cached rows,
3 cached root canonical JSON, 4 parsed-page cache, 5 leaf fragments.
Initial P2 uses archived first generator/catalog fixtures without
mode 5. Final P2/P4 repeat mode 5; churn-and-proof adds wholly
rotating pages and changed/missing leaf controls.

Final changed/missing root and leaf controls passed under race.
