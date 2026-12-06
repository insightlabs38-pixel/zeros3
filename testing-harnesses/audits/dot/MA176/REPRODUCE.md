# Reproduce MA176

Go 1.27. Apply patches/selected.patch or run code/gen.py BASE | gofmt
against exact MA172 SHA-256
68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb.
Expected selected SHA-256:
6ac792a39350ad267c4da4f31698628e816e6fa304cb5b8ed5a138d9e382a192.

For the native catalog panel add code/panel_test.go and LR108's
put_test.go to a minimal module. Run TestMA176CatalogPanel pinned
P2 with GOGC=73 and P4 with GOGC=off; summarize the raw panel logs.
For signed path and regression checks use the full native
MA172 fixture set with code/signed_test.go and selected engine.
Run ^Test(MA176|Snapshot(List|Show|Format|Pages|Create_Concurrent)|CLI_Snapshot_CreateListShowDelete),
and ^Test(MA176|Snapshot(List|Show|Pages|Create_Concurrent)) with -race.
The benchmark test explicitly holds complete baseline results across
the post-scan GC sample and must not be described as server RSS.
