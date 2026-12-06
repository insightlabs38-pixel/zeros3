# Reproduce MA166

Go 1.27, detached DF44 plus selected patches through MA165:
9b6538480da257853a41da2b1d2e23496fb307b82ed96879ada2cf2a91bae540.
Start from the LR103 loose no-stat preview and run
code/small_gate.py PREVIEW selected; gofmt. Apply selected.patch directly
to MA165 if not regenerating.

For comparison generate the LR103 test-only source with LR103/code/gen.py.
Then run code/small_gate.py GENERATED paired; copy small_held_test.go and
wrapper_test.go. 0=MA165, 1=LR103 no-stat preview, 2=no-stat with one-chunk
bypass. Run TestMA166SmallHeld at pinned P2. For the true loose control
start with MA166_LOOSE=yes, ZEROS3_DIRECT_PACK_MIB=0 and
ZEROS3_INGEST_ABLATE=nopipe. Each row is eight exact completions. Initial
one-call small-loose log still showed packed refs and is not loose evidence.
Native signed tests need the full prepared test suite plus
code/signed_test.go and MA165/code/qualification_test.go.
