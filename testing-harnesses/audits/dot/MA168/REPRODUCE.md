# Reproduce MA168

Use Go 1.27 and the detached DF44 selected chain through MA167:
92c9f45b630c678add6e57e3969e13e957c1bd0afa95066a192e8763c8c5deba.
The default writer is not changed. Apply record-preview.patch in
scratch, or generate from BASE using code/gen.py BASE code/codec.go.fixture,
then gofmt. The private enablePartRefs168 call is exercised only by tests
and rejects non-J2 stores. The exhaustive patch is an alternative, not a
second patch to apply. The initial higher-cost prototype is reproducible
with gen-v1.py and codec-v1.go.fixture; optimized exhaustive uses
gen.py and codec-v2.go.fixture.

Use storage_test.go and wrapper/put tests for real native bytes. For the
paired screen test, copy screen_test.go.fixture as screen_test.go (and
storage_test.go). In that scratch code insert
`var studyPartMode168 atomic.Uint32` and use
`encodePart168(record, studyPartMode168.Load()!=1)`; allow the table gate
for `studyPartMode168.Load()==2 || partMayRepeat168(refs)`.
0=JSON, 1=dense, 2=exhaustive, 3=screen + exact. First fence is outside this
steady-state timing. Paired v2 used paired_test.go and the exhaustive
prototype. Native qualification uses the full test suite plus signed_test.go,
storage_test.go and exhaustive_test.go. Compile unpatched BASE to the old
executable and set MA168_OLD to its path to check actual refusal.
