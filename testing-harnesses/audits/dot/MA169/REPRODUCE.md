# Reproduce MA169

Go 1.27. Assemble the selected MA167 engine per ../RECENT_DF44.md,
then check input SHA-256 92c9f45b630c678add6e57e3969e13e957c1bd0afa95066a192e8763c8c5deba.
Apply patches/part-grouping-preview.patch to zeros3.go in a scratch build
or generate it with code/gen.py BASE code/part_batch.go.fixture | gofmt.
Expected preview SHA-256:
52b7ed9ca98d867bbb1da6cacfc861cd3316ffecf0c46669733703fbe0a7ec7f.

For native correctness, put the preview in the same type of isolated
module as MA167, with the DF44 test sources and support fixtures described
in MA167/REPRODUCE.md. Copy code/{qualify,barrier}_test.go only (the
original tests supply the API wrappers). Run both plain and -race:
    go test -count=1 -v -run 'TestMA169|TestFBJ2Grouped(Replay|DamageRefuses|Golden|SyncFailure)|TestMultipart_HappyPath' .

For timing, separately instrument the preview using ../LR106/code/gen.py
and gofmt. Copy code/{wrapper,put,flush}_test.go; run
    go test -count=1 -v -run TestMA169NativePartBatches .
Use pinned P2 and record the full receipt. Modes 0/1 are existing/preview
with no added delay; 2/3 are existing/preview with requested 250 µs at
native journal Sync. OS scheduling can stretch the synthetic delay.
This times commit-ready multipart recipes, not ingest or network.
Each lane has five rotated paired repetitions. Remove instrumentation
before building a standalone binary or drawing conclusions about defaults.
